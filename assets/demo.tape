# commit-canvas demo

Output assets/demo.gif

Set Shell bash
Set FontSize 13
Set Width 1400
Set Height 700
Set Padding 16
Set Theme "Catppuccin Mocha"
Set TypingSpeed 50ms
Set PlaybackSpeed 1

Env PATH "/vhs:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"

# 1. Preview command
Type "commit-canvas preview 'HIRE ME' --align center"
Enter
Sleep 4s

# 2. Preview another message
Type "clear"
Enter
Sleep 300ms
Type "commit-canvas preview 'GO LANG'"
Enter
Sleep 4s

# 3. Interactive TUI
Type "clear"
Enter
Sleep 300ms
Type "commit-canvas"
Enter
Sleep 1s

# Step 1: Message
Type "HELLO"
Sleep 1s
Enter
Sleep 500ms

# Step 2: Author name
Type "John Doe"
Sleep 500ms
Enter
Sleep 500ms

# Step 3: Author email
Type "john@example.com"
Sleep 500ms
Enter
Sleep 500ms

# Step 4: Username (skip)
Enter
Sleep 500ms

# Step 5: Year (skip — rolling window)
Enter
Sleep 500ms

# Step 6: Alignment — move to center
Down
Sleep 500ms
Enter
Sleep 1500ms

# Step 7: Preview — pause to admire
Sleep 3s

# Quit
Ctrl+C
Sleep 1s
