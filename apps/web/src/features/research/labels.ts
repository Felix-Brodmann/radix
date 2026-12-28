export const eventKinds = {
  birth: 'Geburt', death: 'Tod', baptism: 'Taufe', burial: 'Bestattung', marriage: 'Heirat',
  divorce: 'Scheidung', residence: 'Wohnort', move: 'Umzug', occupation: 'Beruf',
  education: 'Ausbildung', custom: 'Benutzerdefiniert',
}
export const precisions = {
  exact: 'Genau', partial: 'Teilweise bekannt', approximate: 'Unsicher / ungefähr', range: 'Zeitraum', unknown: 'Unbekannt',
}
export const sourceKinds = {
  church: 'Kirchenbuch', certificate: 'Urkunde', civil: 'Standesamtsregister', census: 'Volkszählung',
  newspaper: 'Historische Zeitung', chronicle: 'Familienchronik', book: 'Buch', website: 'Webseite', other: 'Sonstige Quelle',
}
export const evidenceStatuses = {
  unassessed: 'Unbewertet', preferred: 'Bevorzugte Angabe', alternative: 'Alternative Angabe', conflicting: 'Widersprüchliche Angabe',
}
export const confidenceLevels = { low: 'Gering', medium: 'Mittel', high: 'Hoch' }
export const noteStatuses = { open: 'Offen', in_progress: 'In Arbeit', closed: 'Abgeschlossen' }
