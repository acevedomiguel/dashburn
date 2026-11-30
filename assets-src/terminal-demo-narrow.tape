# Narrow-terminal capture for the README, showing the stacked layout.
#
# Run from the repository root after `make build`:
#   vhs assets-src/terminal-demo-narrow.tape
#
# Same synthetic fixtures as terminal-demo.tape; no credential or network.

Set Shell bash
Set FontSize 16
Set FontFamily "Menlo"
Set Width 820
Set Height 1100
Set Padding 24
Set TypingSpeed 50ms

Type "clear && env -u NO_COLOR ./dashburn demo"
Enter
Sleep 3s
Screenshot assets-src/terminal-demo-narrow.png
Type "q"
Sleep 500ms
