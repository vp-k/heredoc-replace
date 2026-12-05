#!/bin/sh
case "$(uname -s)" in
Linux) test "$(ps -o nice= -p $$ | tr -d ' ')" = 19 && m="$(taskset -pc $$)" && ! printf '%s\n' "$m" | grep -Eq ': 0([,-]|$)' ;;
Darwin) test "$(ps -o nice= -p $$ | tr -d ' ')" = 19 ;;
*) false ;;
esac
