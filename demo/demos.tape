Output docs/assets/images/demo-demos.gif

Set Shell "bash"
Set FontSize 14
Set Width 1320
Set Height 680
Set Padding 20
Set WindowBar Colorful
Set BorderRadius 10
Set Theme "Catppuccin Mocha"
Set TypingSpeed 30ms

Hide
Type `export PATH="$PWD/bin:$PATH"`
Enter
Type `export PORT_MANAGER_CONFIG="/tmp/pm-vhs-demos.yaml"`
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
Type "# Group Demos1: add Website and Manager"
Enter
Sleep 300ms
Type "port-manager add -g Demos1 -n Website -r 28000-28099 -m Backend=28010:API -m Frontend=28000:UI -m Ollama=28034:LLM"
Enter
Sleep 1.8s

Type "port-manager add -g Demos1 -n Manager -r 28100-28199 -m Backend=28110:API -m Frontend=28100:UI"
Enter
Sleep 1.8s

Type "clear"
Enter
Sleep 300ms

Type "# Group Demos2: add Website"
Enter
Sleep 300ms
Type "port-manager add -g Demos2 -n Website -r 28300-28399 -m Backend=28310:API -m Frontend=28300:UI -m Ollama=28334:LLM"
Enter
Sleep 1.8s

Type "clear"
Enter
Sleep 300ms

Type "# List all 3 websites across both groups (grouped & flat)"
Enter
Sleep 300ms
Type "port-manager list"
Enter
Sleep 2.2s

Type "port-manager list --flat --sort port"
Enter
Sleep 2.6s
Screenshot docs/assets/images/screenshot-demos.png

Type "# Filter by group Demos1"
Enter
Sleep 300ms
Type "port-manager list --group Demos1"
Enter
Sleep 2.2s

Hide
Type `rm -f "$PORT_MANAGER_CONFIG"`
Enter
Show
