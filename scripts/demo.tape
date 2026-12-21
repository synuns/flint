# flint 60-second terminal demo (Charm VHS tape)
# Records the Learn -> Preserve -> Recall -> Supersede -> Audit lifecycle
# against a live isolated database supplied via FLINT_DSN.
#
# Usage:
#   FLINT_DSN="postgresql://flint:pw@127.0.0.1:5499/flint_demo_vhs" vhs scripts/demo.tape

Output assets/flint-demo.gif

Require flint
Require jq

Set Shell "bash"
Set FontSize 14
Set Width 1240
Set Height 620
Set Padding 24
Set Framerate 20
Set TypingSpeed 28ms
Set WaitTimeout 20s
Set WindowBar Colorful
Set BorderRadius 10
Set Margin 14
Set MarginFill "#0E1119"
Set Theme { "name": "flint", "black": "#1C202B", "red": "#F38BA8", "green": "#23C988", "yellow": "#F9E2AF", "blue": "#7F7DB9", "magenta": "#CBA6F7", "cyan": "#7CE8BC", "white": "#DCE1EE", "brightBlack": "#6C738B", "brightRed": "#F38BA8", "brightGreen": "#23C988", "brightYellow": "#F9E2AF", "brightBlue": "#9E9CD6", "brightMagenta": "#CBA6F7", "brightCyan": "#7CE8BC", "brightWhite": "#FFFFFF", "background": "#141720", "foreground": "#E6EAF2", "selection": "#323649", "cursor": "#23C988" }

Hide
Type `export PS1='\[\e[38;2;35;201;136m\]❯ \[\e[0m\]'`
Enter
Sleep 250ms
Wait /^❯$/
Type "clear"
Enter
Sleep 250ms
Wait /^❯$/
Sleep 300ms
Show

# Act 1: Learn — record a decision (unproven writes stay pending)
Type "# 1. LEARN — write a decision (lands pending, never blindly injected)"
Enter
Sleep 250ms
Wait /^❯$/
Sleep 300ms
Type `echo '{"topic":"api gateway","summary":"The API gateway retries idempotent POSTs twice","confidence":0.8,"tags":["adr"]}' | flint write knowledge`
Enter
Sleep 300ms
Wait /^❯$/
Sleep 1.5s

# Act 2: Preserve — inspect queue & promote with an explicit claim
Type "# 2. PRESERVE — review queue & carve as a Doltgres commit"
Enter
Sleep 250ms
Wait /^❯$/
Sleep 300ms
Type "flint pending | cat"
Enter
Sleep 300ms
Wait /^❯$/
Sleep 1.8s
Type "flint approve --id 1 --claim decision"
Enter
Sleep 300ms
Wait /^❯$/
Sleep 1.4s

# Act 3: Recall — next session starts from that spark
Type "# 3. RECALL — next session starts from that spark + deterministic search"
Enter
Sleep 250ms
Wait /^❯$/
Sleep 300ms
Type "flint hot --session session-2"
Enter
Sleep 300ms
Wait /^❯$/
Sleep 1.8s
Type "flint read gateway"
Enter
Sleep 300ms
Wait /^❯$/
Sleep 2.2s

# Act 4: Evolve & Audit — Git for agent memory
Type "clear"
Enter
Sleep 250ms
Wait /^❯$/
Sleep 300ms
Type "# 4. EVOLVE & AUDIT — policy changes -> duplicate echo, supersede, commit log"
Enter
Sleep 250ms
Wait /^❯$/
Sleep 300ms
Type `echo '{"topic":"api gateway","summary":"The API gateway retries idempotent POSTs three times with backoff","confidence":0.9,"tags":["adr"]}' | flint write knowledge`
Enter
Sleep 300ms
Wait /^❯$/
Sleep 1.8s
Type "flint approve --id 2 --claim decision --supersede 1"
Enter
Sleep 300ms
Wait /^❯$/
Sleep 1.5s
Type `flint audit --limit 5 | jq -r '.log[] | "\(.commit_hash[:8])  \(.message)"'`
Enter
Sleep 300ms
Wait /^❯$/
Sleep 4s
