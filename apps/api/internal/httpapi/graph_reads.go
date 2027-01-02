package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"radix.local/api/internal/database"
	"radix.local/api/internal/database/schemagen"
)

const (
	graphStateLimit = 4000  // per direction, including the focus
	graphWorkLimit  = 50000 // fetched adjacency rows, including depth probes
	graphEdgeLimit  = 2000  // parents and episodes combined
	graphByteLimit  = 4 << 20
)

func graphTooLarge() error {
	return &researchError{problem: problem{422, ProblemCodeGraphTooLarge, "Der Stammbaumausschnitt überschreitet das Auswertungsbudget"}}
}

func (s projectServer) GetGraph(w http.ResponseWriter, r *http.Request, tree TreeId, p GetGraphParams) {
	_, _, ok := researchQuery(w, r, nil, "focus", "depth", "direction", "maxNodes", "includePartners")
	if !ok || !researchPath(w, tree, p.Focus) {
		return
	}
	direction := GraphDirection(valueOr(p.Direction, "family"))
	depth, maxNodes := valueOr(p.Depth, 2), valueOr(p.MaxNodes, 150)
	if !direction.Valid() || depth < 0 || depth > 8 || maxNodes < 1 || maxNodes > 500 {
		invalidRequest.write(w)
		return
	}
	s.readResearch(w, r, tree, func(ctx context.Context, q *schemagen.Queries, _ database.Snapshot) (any, error) {
		bounded, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
		defer cancel()
		graph, err := readGraph(bounded, q, tree, p.Focus, direction, depth, maxNodes, valueOr(p.IncludePartners, true))
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if errors.Is(bounded.Err(), context.DeadlineExceeded) {
			return nil, graphTooLarge()
		}
		if err != nil {
			return nil, err
		}
		body, err := json.Marshal(graph)
		if len(body) > graphByteLimit {
			return nil, graphTooLarge()
		}
		return json.RawMessage(body), err
	})
}

type graphWalk struct {
	ancestors bool
	levels    [][]string
	neighbors map[string][]ParentageEdge
}

func (walk graphWalk) direction() GraphFrontierDirection {
	if walk.ancestors {
		return "ancestors"
	}
	return "descendants"
}

func (walk graphWalk) neighbor(edge ParentageEdge) string {
	if walk.ancestors {
		return edge.ParentId
	}
	return edge.ChildId
}

func (walk *graphWalk) load(ctx context.Context, q *schemagen.Queries, tree string, ids []string, budget *int64) error {
	missing := make([]string, 0, len(ids))
	for _, id := range ids {
		if _, ok := walk.neighbors[id]; !ok {
			missing = append(missing, id)
			walk.neighbors[id] = nil
		}
	}
	if len(missing) == 0 {
		return nil
	}
	add := func(assertion, question, parent, child, kind string) {
		edge := ParentageEdge{AssertionId: assertion, QuestionId: question, ParentId: parent, ChildId: child, Kind: ParentageKind(kind)}
		id := edge.ParentId
		if walk.ancestors {
			id = edge.ChildId
		}
		walk.neighbors[id] = append(walk.neighbors[id], edge)
	}
	if walk.ancestors {
		rows, err := q.GraphParents(ctx, schemagen.GraphParentsParams{Ids: idsJSON(missing), ProjectID: tree, EdgeBudget: *budget + 1})
		if err != nil {
			return err
		}
		*budget -= int64(len(rows))
		for _, row := range rows {
			add(row.AssertionID, row.QuestionID, row.ParentID.String, row.ChildID.String, row.Kind.String)
		}
	} else {
		rows, err := q.GraphChildren(ctx, schemagen.GraphChildrenParams{Ids: idsJSON(missing), ProjectID: tree, EdgeBudget: *budget + 1})
		if err != nil {
			return err
		}
		*budget -= int64(len(rows))
		for _, row := range rows {
			add(row.AssertionID, row.QuestionID, row.ParentID.String, row.ChildID.String, row.Kind.String)
		}
	}
	if *budget < 0 {
		return graphTooLarge()
	}
	for _, id := range missing {
		slices.SortFunc(walk.neighbors[id], func(a, b ParentageEdge) int {
			return strings.Compare(a.AssertionId, b.AssertionId)
		})
	}
	return nil
}

func walkGraph(ctx context.Context, q *schemagen.Queries, tree, focus string, ancestors bool, depth int, budget *int64) (graphWalk, error) {
	walk := graphWalk{ancestors: ancestors, levels: [][]string{{focus}}, neighbors: make(map[string][]ParentageEdge)}
	states := graphStateLimit - 1
	for level := 0; level <= depth; level++ {
		ids := walk.levels[level]
		if err := walk.load(ctx, q, tree, ids, budget); err != nil {
			return walk, err
		}
		if level == depth || len(ids) == 0 {
			break
		}
		next := make(map[string]struct{})
		for _, id := range ids {
			for _, edge := range walk.neighbors[id] {
				next[walk.neighbor(edge)] = struct{}{}
			}
		}
		nextIDs := slices.Sorted(maps.Keys(next))
		nextIDs = nextIDs[:min(len(nextIDs), states)]
		states -= len(nextIDs)
		walk.levels = append(walk.levels, nextIDs)
	}
	return walk, nil
}

type graphSelection struct {
	graph    Graph
	ids      []string
	node     map[string]int
	frontier map[[2]string]GraphFrontierReason
	limit    int
}

func (s *graphSelection) addNode(id string, generation int, role GraphNodeRole) bool {
	if _, ok := s.node[id]; ok {
		return true
	}
	if len(s.ids) == s.limit {
		return false
	}
	s.node[id] = len(s.ids)
	s.ids = append(s.ids, id)
	s.graph.Nodes = append(s.graph.Nodes, GraphNode{Generation: generation, Role: role})
	return true
}

func (s *graphSelection) mark(id string, direction GraphFrontierDirection, reason GraphFrontierReason) {
	key := [2]string{id, string(direction)}
	// Prefer a resource limit over a depth hint if both affect this branch.
	if old := s.frontier[key]; old == "" || old == "depth" {
		s.frontier[key] = reason
	}
	s.graph.Truncated = true
}

func (s *graphSelection) parentEdges(walks []graphWalk) {
	type step struct {
		edge      ParentageEdge
		from      string
		direction GraphFrontierDirection
	}
	var eligible []step
	seen := make(map[string]bool)
	discovery := make(map[string]bool)
	reached := map[string]bool{s.ids[0]: true}
	for _, walk := range walks {
		for level, ids := range walk.levels {
			if level == s.graph.Depth || len(ids) == 0 {
				break
			}
			for _, id := range ids {
				if _, displayed := s.node[id]; !displayed {
					continue
				}
				for _, edge := range walk.neighbors[id] {
					next := walk.neighbor(edge)
					_, found := slices.BinarySearch(walk.levels[level+1], next)
					_, nextDisplayed := s.node[next]
					switch {
					case !found:
						s.mark(id, walk.direction(), "state_limit")
					case !nextDisplayed:
						s.mark(id, walk.direction(), "node_limit")
					case !seen[edge.AssertionId]:
						eligible = append(eligible, step{edge, id, walk.direction()})
						seen[edge.AssertionId] = true
						if !reached[next] {
							discovery[edge.AssertionId] = true
							reached[next] = true
						}
						continue
					default:
						continue
					}
					if walk.ancestors {
						s.graph.AncestorCountsComplete = false
					}
				}
			}
		}
	}
	// Reserve a connection to the focus for every selected relative. Additional
	// paths use the rest of the edge budget in deterministic traversal order.
	extra := graphEdgeLimit - len(discovery)
	clear(seen)
	for _, candidate := range eligible {
		if !discovery[candidate.edge.AssertionId] {
			if extra == 0 {
				s.mark(candidate.from, candidate.direction, "edge_limit")
				if candidate.direction == "ancestors" {
					s.graph.AncestorCountsComplete = false
				}
				continue
			}
			extra--
		}
		s.graph.ParentEdges = append(s.graph.ParentEdges, candidate.edge)
		seen[candidate.edge.AssertionId] = true
	}
	for _, walk := range walks {
		if len(walk.levels) <= s.graph.Depth {
			continue
		}
		for _, id := range walk.levels[s.graph.Depth] {
			if _, displayed := s.node[id]; displayed && slices.ContainsFunc(walk.neighbors[id], func(edge ParentageEdge) bool {
				return !seen[edge.AssertionId]
			}) {
				s.mark(id, walk.direction(), "depth")
			}
		}
	}
}

func (s *graphSelection) countAncestors(focus string) {
	parents := make(map[string][]string)
	for _, edge := range s.graph.ParentEdges {
		if edge.Kind == "biological" && !slices.Contains(parents[edge.ChildId], edge.ParentId) {
			parents[edge.ChildId] = append(parents[edge.ChildId], edge.ParentId)
		}
	}
	total := make(map[string]int)
	level := map[string]int{focus: 1}
	for i := 0; i < s.graph.Depth; i++ {
		next := make(map[string]int)
		for child, paths := range level {
			for _, parent := range parents[child] {
				next[parent] = min(2, next[parent]+paths)
				total[parent] = min(2, total[parent]+paths)
			}
		}
		level = next
	}
	for id, paths := range total {
		s.graph.Nodes[s.node[id]].SharedAncestor = paths == 2
	}
}

func (s *graphSelection) partners(ctx context.Context, q *schemagen.Queries, tree string, budget int64) error {
	rows, err := q.GraphPartners(ctx, schemagen.GraphPartnersParams{Ids: idsJSON(s.ids), ProjectID: tree, EdgeBudget: budget + 1})
	if err != nil {
		return err
	}
	if int64(len(rows)) > budget {
		return graphTooLarge()
	}
	base := len(s.ids)
	byPerson := make(map[string][]schemagen.GraphPartnersRow)
	for _, row := range rows {
		for _, id := range []string{row.PersonValueID.String, row.SecondPersonID.String} {
			if index, ok := s.node[id]; ok && index < base {
				byPerson[id] = append(byPerson[id], row)
			}
		}
	}
	// Base nodes have shortest distance first. At equal distance, use their UUID.
	ordered := slices.Clone(s.ids)
	slices.SortStableFunc(ordered, func(a, b string) int {
		distance := func(id string) int {
			d := s.graph.Nodes[s.node[id]].Generation
			return max(d, -d)
		}
		if diff := distance(a) - distance(b); diff != 0 {
			return diff
		}
		return strings.Compare(a, b)
	})
	seen := make(map[string]bool)
	for _, id := range ordered {
		adjacent := byPerson[id]
		slices.SortFunc(adjacent, func(a, b schemagen.GraphPartnersRow) int { return strings.Compare(a.EpisodeID, b.EpisodeID) })
		for _, row := range adjacent {
			if seen[row.EpisodeID] {
				continue
			}
			if len(s.graph.ParentEdges)+len(s.graph.PartnerEdges) >= graphEdgeLimit {
				s.mark(id, "partners", "edge_limit")
				continue
			}
			other := row.PersonValueID.String
			if other == id {
				other = row.SecondPersonID.String
			}
			if !s.addNode(other, s.graph.Nodes[s.node[id]].Generation, "partner") {
				s.mark(id, "partners", "node_limit")
				continue
			}
			seen[row.EpisodeID] = true
			s.graph.PartnerEdges = append(s.graph.PartnerEdges, PartnerEdge{EpisodeId: row.EpisodeID, AssertionId: row.AssertionID,
				FamilyId: row.FamilyID, PersonIds: []string{row.PersonValueID.String, row.SecondPersonID.String}})
		}
	}
	return nil
}

func (s *graphSelection) families(ctx context.Context, q *schemagen.Queries, tree string) error {
	ids := make([]string, 0, len(s.graph.ParentEdges))
	for _, edge := range s.graph.ParentEdges {
		ids = append(ids, edge.AssertionId)
	}
	contexts, err := q.GraphParentContexts(ctx, schemagen.GraphParentContextsParams{Ids: idsJSON(ids), ProjectID: tree})
	if err != nil {
		return err
	}
	byEdge := make(map[string][]string, len(contexts))
	for _, row := range contexts {
		var familyIDs []string
		if err := json.Unmarshal([]byte(row.Families), &familyIDs); err != nil {
			return err
		}
		byEdge[row.AssertionID] = familyIDs
	}
	families := make(map[string]bool)
	for _, edge := range s.graph.PartnerEdges {
		families[edge.FamilyId] = true
	}
	for i := range s.graph.ParentEdges {
		edge := &s.graph.ParentEdges[i]
		contextIDs := byEdge[edge.AssertionId]
		refs := make([]string, 0, min(len(contextIDs), 20))
		for _, id := range contextIDs {
			if len(refs) == 20 || (!families[id] && len(families) == graphEdgeLimit) {
				more := true
				edge.MoreFamilies = &more
				s.graph.Truncated = true
				continue
			}
			families[id] = true
			refs = append(refs, id)
		}
		if len(refs) > 0 {
			edge.FamilyIds = &refs
		}
	}
	rows, err := q.GraphFamilyLabels(ctx, schemagen.GraphFamilyLabelsParams{Ids: idsJSON(slices.Sorted(maps.Keys(families))), ProjectID: tree})
	if err != nil {
		return err
	}
	labels := make([]FamilySummary, 0, len(rows))
	for _, row := range rows {
		labels = append(labels, FamilySummary{Id: row.ID, Label: row.Label})
	}
	if err := populateFamilyLabels(ctx, q, tree, labels); err != nil {
		return err
	}
	for _, item := range labels {
		s.graph.Families = append(s.graph.Families, GraphFamily{Id: item.Id, Label: item.Label})
	}
	return nil
}

func readGraph(ctx context.Context, q *schemagen.Queries, tree, requested string, direction GraphDirection, depth, maxNodes int, includePartners bool) (Graph, error) {
	focus, err := q.ResolvePerson(ctx, schemagen.ResolvePersonParams{ProjectID: tree, PersonID: requested})
	if err != nil {
		return Graph{}, absent(err)
	}
	resolution := PersonResolution{RequestedPersonId: requested, CanonicalPersonId: focus, Kind: "active"}
	if requested != focus {
		resolution.Kind = "merged"
	}
	s := graphSelection{graph: Graph{Focus: resolution, Direction: direction, Depth: depth,
		AncestorCountsComplete: true, Nodes: []GraphNode{}, ParentEdges: []ParentageEdge{},
		PartnerEdges: []PartnerEdge{}, Families: []GraphFamily{}, Frontier: []GraphFrontier{}},
		node: make(map[string]int), frontier: make(map[[2]string]GraphFrontierReason), limit: maxNodes}
	s.addNode(focus, 0, "focus")
	budget := int64(graphWorkLimit)
	var walks []graphWalk
	for _, ancestors := range []bool{true, false} {
		if ancestors && direction == "descendants" || !ancestors && direction == "ancestors" {
			continue
		}
		walk, err := walkGraph(ctx, q, tree, focus, ancestors, depth, &budget)
		if err != nil {
			return Graph{}, err
		}
		walks = append(walks, walk)
	}
	for level := 1; level <= depth; level++ {
		for _, walk := range walks {
			if level >= len(walk.levels) {
				continue
			}
			generation := level
			if walk.ancestors {
				generation = -level
			}
			for _, id := range walk.levels[level] {
				s.addNode(id, generation, "relative")
			}
		}
	}
	s.parentEdges(walks)
	if direction != "descendants" {
		s.countAncestors(focus)
	}
	if includePartners {
		if err := s.partners(ctx, q, tree, budget); err != nil {
			return Graph{}, err
		}
	}
	if err := s.families(ctx, q, tree); err != nil {
		return Graph{}, err
	}
	people, err := relationshipPeople(ctx, q, tree, s.ids)
	if err != nil {
		return Graph{}, err
	}
	for i, id := range s.ids {
		s.graph.Nodes[i].Person = people[id]
		for _, direction := range []GraphFrontierDirection{"ancestors", "descendants", "partners"} {
			if reason := s.frontier[[2]string{id, string(direction)}]; reason != "" {
				s.graph.Frontier = append(s.graph.Frontier, GraphFrontier{PersonId: id, Direction: direction, Reason: reason})
			}
		}
	}
	return s.graph, nil
}
