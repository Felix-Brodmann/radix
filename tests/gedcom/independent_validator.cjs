// Run from any directory with the path to the temporary validator installation.
const assert = require("node:assert/strict")
const fs = require("node:fs")
const path = require("node:path")
const {TextDecoder} = require("node:util")

const install = path.resolve(process.argv[2] || "")
const {GedcomDocument} = require(path.join(install, "node_modules/@domorium/validator/dist/index.cjs.js"))
const {version} = require(path.join(install, "node_modules/@domorium/validator/package.json"))
const fixtures = path.join(__dirname, "../fixtures/gedcom")
console.log(`@domorium/validator ${version}`)

const expectedInvalid = new Map([
  ["date", ["VAL014"]],
  ["hierarchy", ["invalid-level"]],
  ["unknown-standard-tag", ["VAL001"]],
  ["unsupported-encoding-5.ged", []],
  ["unsupported-encoding-7.ged", ["VAL001"]],
  ["xref-duplicate", []],
  ["xref-missing", ["unresolved-xref"]],
])
for (const group of ["standard", "variants", "invalid"]) {
  for (const name of fs.readdirSync(path.join(fixtures, group)).filter(name => name.endsWith(".ged"))) {
    if (/encoding-(ansel|utf16|utf8)/.test(name)) {
      console.log(group, name, "skipped by string-based validator")
      continue
    }
    const input = fs.readFileSync(path.join(fixtures, group, name))
    const text = new TextDecoder("utf-8", {fatal: true}).decode(input)
    const document = new GedcomDocument().createDocument(text)
    const codes = document.getErrors().map(issue => issue.code).sort()
    if (group === "standard") assert.deepEqual(codes, [], name)
    if (group === "invalid") {
      const expected = expectedInvalid.get(name) ?? expectedInvalid.get(name.replace(/-[57]\.ged$/, ""))
      assert.deepEqual(codes, expected, name)
    }
    console.log(group, name, codes.join(", ") || "no diagnostics")
  }
}
