# Prints each scalar in a JSON file as "path<TAB>value", such as "tiers.0.id<TAB>small".
# Setup can't rely on jq or Python, because macOS and minimal Linux systems don't include them.
function fail(why) { print "json.awk: " why " at character " pos > "/dev/stderr"; failed = 1; exit 1 }
function skip() { while (substr(text, pos, 1) ~ /[ \t\r\n]/) pos++ }
function string(  out, c) {
  pos++
  while ((c = substr(text, pos, 1)) != "\"") {
    if (c == "") fail("unterminated string")
    if (c == "\\") {
      pos++
      c = substr(text, pos, 1)
      if (c == "u") c = "\\u"
      else if (c == "n" || c == "t" || c == "r" || c == "b" || c == "f") c = " "
    }
    out = out c
    pos++
  }
  pos++
  return out
}
function value(path,  c, i, key, start) {
  skip()
  c = substr(text, pos, 1)
  if (c == "{" || c == "[") {
    pos++
    skip()
    if (substr(text, pos, 1) == (c == "{" ? "}" : "]")) { pos++; return }
    for (i = 0; ; i++) {
      key = i
      if (c == "{") {
        skip()
        if (substr(text, pos, 1) != "\"") fail("expected a key")
        key = string()
        skip()
        if (substr(text, pos, 1) != ":") fail("expected a colon")
        pos++
      }
      value(path == "" ? key : path "." key)
      skip()
      start = substr(text, pos, 1)
      pos++
      if (start == (c == "{" ? "}" : "]")) return
      if (start != ",") fail("expected a comma")
    }
  }
  if (c == "\"") { print path "\t" string(); return }
  start = pos
  while (substr(text, pos, 1) ~ /[-+.0-9a-zA-Z]/) pos++
  if (pos == start) fail("unexpected input")
  print path "\t" substr(text, start, pos - start)
}
{ text = text $0 "\n" }
END { if (!failed) { pos = 1; value("") } }
