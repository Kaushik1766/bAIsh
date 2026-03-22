package shell

import "fmt"

func ZshInitScript(binary string) string {
	return fmt.Sprintf(`
if [[ -z "$__baish_prev_tab_widget" ]]; then
  __baish_prev_tab_widget="$(bindkey '^I' | awk '{print $2}')"
  if [[ -z "$__baish_prev_tab_widget" || "$__baish_prev_tab_widget" == "undefined-key" || "$__baish_prev_tab_widget" == "__baish_tab_widget" ]]; then
    __baish_prev_tab_widget="expand-or-complete"
  fi
fi

__baish_tab_widget() {
  local current="$BUFFER"
  local suggestion
  suggestion="$(%s complete --line "$current" 2>/dev/null)"

  if [[ -n "$suggestion" && "$suggestion" != "$current" ]]; then
    BUFFER="$suggestion"
    CURSOR=${#BUFFER}
    zle redisplay
    return 0
  fi

  zle "$__baish_prev_tab_widget"
}

zle -N __baish_tab_widget
bindkey '^I' __baish_tab_widget
`, binary)
}
