package shell

import "fmt"

func BashInitScript(binary string) string {
	return fmt.Sprintf(`
__baish_tab() {
  local current="${READLINE_LINE}"
  local suggestion
  suggestion="$(%s complete --line "$current" 2>/dev/null)"

  if [[ -n "$suggestion" && "$suggestion" != "$current" ]]; then
    READLINE_LINE="$suggestion"
    READLINE_POINT=${#READLINE_LINE}
  fi
}

bind -x '"\t":__baish_tab'
`, binary)
}
