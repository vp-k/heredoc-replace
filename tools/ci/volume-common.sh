set -euo pipefail

work=$(mktemp -d "${RUNNER_TEMP:-${TMPDIR:-/tmp}}/myedit-volumes.XXXXXXXX")
binary="$work/myedit"
mountpoint="$work/volume"
mkdir "$mountpoint"
go build -p 1 -o "$binary" ./cmd/myedit

test_volume() {
    local kind=$1 want=$2 root state scope rc output
    echo "volume=$kind expected=$want"
    for scope in target state; do
        root="$work/root"
        state="$work/state"
        if [ "$scope" = target ]; then root="$mountpoint/root"; fi
        if [ "$scope" = state ]; then state="$mountpoint/state"; fi
        mkdir -p "$root" "$state"
        rc=0
        output=$(cd "$root" || exit; export XDG_STATE_HOME="$state" HOME="$state"; unset MYEDIT_ROOT
            printf '%s\n' '@@@ WRITE abcd' 'volume check' '@@@ DONE abcd' '@@@ END abcd ✓' |
                "$binary" write "$kind-$scope.txt" --json) || rc=$?
        printf '%s scope=%s exit=%s %s\n' "$kind" "$scope" "$rc" "$output"
        if [ "$want" = supported ]; then
            [ "$rc" -eq 0 ]
            [[ "$output" == *'"written":"yes"'* ]]
            [ "$(cat "$root/$kind-$scope.txt")" = "volume check" ]
            output=$(cd "$root" || exit; export XDG_STATE_HOME="$state" HOME="$state"; unset MYEDIT_ROOT
                "$binary" undo "$kind-$scope.txt" --json)
            [[ "$output" == *'"change":"deleted"'* ]]
        else
            [ "$rc" -eq 22 ]
            [[ "$output" == *'"code":"io-error"'* ]]
        fi
        [ ! -e "$root/$kind-$scope.txt" ]
    done
}
