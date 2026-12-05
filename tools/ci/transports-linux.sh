#!/usr/bin/env bash
set -euo pipefail

work=$(mktemp -d "$RUNNER_TEMP/myedit-transports.XXXXXXXX")
sshd_pid=
container=
cleanup() {
    if [ -n "$container" ]; then docker rm -f "$container" >/dev/null || true; fi
    if [ -n "$sshd_pid" ]; then sudo kill "$sshd_pid" || true; wait "$sshd_pid" || true; fi
    rm -rf -- "$work"
}
trap cleanup EXIT
mkdir "$work/root" "$work/state" "$work/bin"
go build -p 1 -o "$work/bin/myedit" ./cmd/myedit
printf '%s\n' '@@@ WRITE abcd' '한글' '@@@ DONE abcd' '@@@ END abcd ✓' >"$work/request"

check_write() {
    local file=$1 output=$2
    [[ "$output" == *'"written":"yes"'* && "$output" == *'"change":"created"'* ]]
    [ "$(cat "$work/root/$file")" = '한글' ]
}

# Both transports run as the CI account and use mounted, separate root and state paths.
container=$(docker run -d --user "$(id -u):$(id -g)" \
    --mount "type=bind,source=$work,target=/myedit" \
    --workdir /myedit/root --env HOME=/myedit/state --env XDG_STATE_HOME=/myedit/state \
    ubuntu:24.04 sleep infinity)
remote_docker=$(docker exec "$container" mktemp -d /tmp/myedit.XXXXXXXX)
output=$(docker exec -i "$container" sh -c \
    'tee "$1/request" | /myedit/bin/myedit write docker-stdin.txt --json' sh "$remote_docker" <"$work/request")
docker cp "$container:$remote_docker/request" "$work/docker-captured"
cmp "$work/request" "$work/docker-captured"
od -An -tx1 "$work/docker-captured"
check_write docker-stdin.txt "$output"

home_fs=$(docker exec "$container" stat -f -c %T /tmp)
rc=0
output=$(docker exec -i --env HOME=/tmp --env XDG_STATE_HOME= "$container" \
    /myedit/bin/myedit write docker-default-home.txt --json <"$work/request") || rc=$?
printf 'container home filesystem=%s exit=%s %s\n' "$home_fs" "$rc" "$output"
if [ "$home_fs" = overlayfs ]; then
    [ "$rc" -eq 22 ]
    [[ "$output" == *'"code":"io-error"'* ]]
    [ ! -e "$work/root/docker-default-home.txt" ]
else
    [ "$rc" -eq 0 ]
    check_write docker-default-home.txt "$output"
fi

front=$(docker exec "$container" mktemp -d /myedit/first.XXXXXXXX)
back=$(docker exec "$container" mktemp -d /myedit/second.XXXXXXXX)
docker cp "$work/request" "$container:$front/request"
docker cp "$work/request" "$container:$back/request"
output=$(docker exec "$container" /myedit/bin/myedit write docker-second.txt --json --input="$back/request")
check_write docker-second.txt "$output"
docker exec "$container" rm -- "$back/request"
cmp "$work/request" "$work/${front#/myedit/}/request"
output=$(docker exec "$container" /myedit/bin/myedit write docker-first.txt --json --input="$front/request")
check_write docker-first.txt "$output"

ssh-keygen -q -t ed25519 -N '' -f "$work/client"
ssh-keygen -q -t ed25519 -N '' -f "$work/host"
port=$(python -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1])')
{
    printf '%s\n' 'ListenAddress 127.0.0.1' "Port $port" "HostKey $work/host" "PidFile $work/sshd.pid"
    printf '%s\n' "AuthorizedKeysFile $work/client.pub" "AllowUsers $(id -un)" 'PasswordAuthentication no'
    printf '%s\n' 'KbdInteractiveAuthentication no' 'UsePAM yes' 'Subsystem sftp internal-sftp'
} >"$work/sshd.conf"
sudo install -d -m 0755 /run/sshd
sudo /usr/sbin/sshd -t -f "$work/sshd.conf"
sudo /usr/sbin/sshd -f "$work/sshd.conf"
sshd_pid=$(sudo cat "$work/sshd.pid")
printf '[127.0.0.1]:%s ' "$port" >"$work/known_hosts"
cut -d ' ' -f1-2 "$work/host.pub" >>"$work/known_hosts"
options=(-i "$work/client" -o IdentitiesOnly=yes -o BatchMode=yes -o "UserKnownHostsFile=$work/known_hosts")
ssh_command=(ssh "${options[@]}" -p "$port" 127.0.0.1)
remote_run="cd '$work/root' && export HOME='$work/state' XDG_STATE_HOME='$work/state' && '$work/bin/myedit'"

output=$("${ssh_command[@]}" "tee '$work/ssh-captured' | ($remote_run write ssh-stdin.txt --json)" <"$work/request")
cmp "$work/request" "$work/ssh-captured"
od -An -tx1 "$work/ssh-captured"
check_write ssh-stdin.txt "$output"
rc=0
timeout 15s ssh -t "${options[@]}" -p "$port" 127.0.0.1 \
    "tee '$work/ssh-tty-captured' | ($remote_run write ssh-tty.txt --json)" <"$work/request" || rc=$?
printf 'ssh -t exit=%s\n' "$rc"
if [ -f "$work/ssh-tty-captured" ]; then od -An -tx1 "$work/ssh-tty-captured"; fi
[ "$rc" -ne 124 ]

front=$("${ssh_command[@]}" "mktemp -d '$work/ssh-first.XXXXXXXX'")
back=$("${ssh_command[@]}" "mktemp -d '$work/ssh-second.XXXXXXXX'")
scp "${options[@]}" -P "$port" "$work/request" "127.0.0.1:$front/request"
scp "${options[@]}" -P "$port" "$work/request" "127.0.0.1:$back/request"
output=$("${ssh_command[@]}" "$remote_run write ssh-second.txt --json --input='$back/request'")
check_write ssh-second.txt "$output"
"${ssh_command[@]}" "rm -- '$back/request'"
cmp "$work/request" "$front/request"
output=$("${ssh_command[@]}" "$remote_run write ssh-first.txt --json --input='$front/request'")
check_write ssh-first.txt "$output"

export MYEDIT_CI_REQUEST="$work/request" MYEDIT_CI_CONTAINER="$container" MYEDIT_CI_SSH_PORT="$port"
export MYEDIT_CI_SSH_KEY="$work/client" MYEDIT_CI_KNOWN_HOSTS="$work/known_hosts"
export MYEDIT_CI_SSH_COMMAND="tee '$work/ssh-pwsh-captured' | ($remote_run write ssh-pwsh.txt --json)"
output=$(pwsh -NoProfile -NonInteractive -Command '
    Get-Content -Raw -Encoding UTF8 -LiteralPath $env:MYEDIT_CI_REQUEST |
        ssh -i $env:MYEDIT_CI_SSH_KEY -o BatchMode=yes -o IdentitiesOnly=yes -o "UserKnownHostsFile=$env:MYEDIT_CI_KNOWN_HOSTS" -p $env:MYEDIT_CI_SSH_PORT 127.0.0.1 $env:MYEDIT_CI_SSH_COMMAND
    exit $LASTEXITCODE
')
check_write ssh-pwsh.txt "$output"
od -An -tx1 "$work/ssh-pwsh-captured"
output=$(pwsh -NoProfile -NonInteractive -Command '
    Get-Content -Raw -Encoding UTF8 -LiteralPath $env:MYEDIT_CI_REQUEST |
        docker exec -i $env:MYEDIT_CI_CONTAINER sh -c "tee /myedit/docker-pwsh-captured | /myedit/bin/myedit write docker-pwsh.txt --json"
    exit $LASTEXITCODE
')
check_write docker-pwsh.txt "$output"
od -An -tx1 "$work/docker-pwsh-captured"
python - "$work" <<'PY'
from pathlib import Path
import sys

root = Path(sys.argv[1])
request = (root / 'request').read_bytes()
for filename in ('ssh-pwsh-captured', 'docker-pwsh-captured'):
    actual = (root / filename).read_bytes()
    assert actual in (request, request + b'\n', request + b'\r\n'), (filename, actual)
PY

for code in 125 126 127; do
    rc=0
    "${ssh_command[@]}" "exit $code" || rc=$?
    printf 'ssh remote exit=%s\n' "$rc"
    [ "$rc" -eq "$code" ]
done

rc=0
docker exec "$container" /myedit/bin/missing 2>&1 || rc=$?
printf 'docker missing exit=%s\n' "$rc"
[ "$rc" -eq 127 ]
cp "$work/bin/myedit" "$work/bin/nonexecutable"
chmod 0600 "$work/bin/nonexecutable"
rc=0
docker exec "$container" /myedit/bin/nonexecutable 2>&1 || rc=$?
printf 'docker nonexecutable exit=%s\n' "$rc"
[ "$rc" -eq 126 ]
docker stop --timeout 5 "$container" >/dev/null
rc=0
docker exec "$container" /myedit/bin/myedit 2>&1 || rc=$?
printf 'docker stopped exit=%s\n' "$rc"
[[ "$rc" = 125 || "$rc" = 126 || "$rc" = 127 || "$rc" = 1 ]]
