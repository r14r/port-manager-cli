Output docs/assets/images/demo-scan.gif

Set Shell "bash"
Set FontSize 14
Set Width 1280
Set Height 680
Set Padding 20
Set WindowBar Colorful
Set BorderRadius 10
Set Theme "Catppuccin Mocha"
Set TypingSpeed 32ms

Hide
Type `export PATH="$PWD/bin:$PATH"`
Enter
Type `export PORT_MANAGER_CONFIG="/tmp/pm-vhs-scan.yaml"`
Enter
Type `rm -f "$PORT_MANAGER_CONFIG"`
Enter
Type `export PS1="\[\033[1;36m\]❯\[\033[0m\] "`
Enter
Type "clear"
Enter
Sleep 400ms
Show

Sleep 500ms
Type "# Scan Demos/Advanced for apps & port definitions"
Enter
Sleep 300ms
Type "port-manager scan Demos/Advanced"
Enter
Sleep 2.8s
Screenshot docs/assets/images/screenshot-scan.png

Type "clear"
Enter
Sleep 300ms

Type "# Register discovered ports directly into ports.yaml"
Enter
Sleep 300ms
Type "port-manager scan Demos/Advanced --register --group Demos --name Advanced --range 68000-68999"
Enter
Sleep 2.4s

Type "# Verify no unregistered ports remain"
Enter
Sleep 300ms
Type "port-manager scan Demos/Advanced --unregistered"
Enter
Sleep 2.2s

Hide
Type `rm -f "$PORT_MANAGER_CONFIG"`
Enter
Show
