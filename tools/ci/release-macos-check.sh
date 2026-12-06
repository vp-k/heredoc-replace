#!/usr/bin/env bash
set -euo pipefail

if [ "$(uname -s)" != Darwin ] || [ "$#" -ne 1 ]; then
    printf 'Usage on macOS: bash macos-release-check.sh DIRECTORY_WITH_RELEASE_ASSETS\n' >&2
    exit 2
fi

assets=$(cd -- "$1" && pwd -P)
source=$(git rev-parse --show-toplevel)
expected_commit=5e4fbbb6a67bbf181fd54bf03d9083f7b47e78a1
if [ "$(git -C "$source" rev-parse HEAD)" != "$expected_commit" ]; then
    printf 'Check out the release commit before running this verification: %s\n' "$expected_commit" >&2
    exit 2
fi

case "$(uname -m)" in
    arm64) machine=arm64 ;;
    x86_64) machine=amd64 ;;
    *) printf 'Unsupported macOS architecture\n' >&2; exit 2 ;;
esac

work=$(mktemp -d /private/tmp/hr.XXXXXX)
chgrp "$(id -gn)" "$work"
volume="$work/v"
mounted=no
cleanup() {
    if [ "$mounted" = yes ]; then
        hdiutil detach "$volume" >/dev/null || return
    fi
    rm -rf -- "$work"
}
trap cleanup EXIT

verify_package() (
    architecture=$1
    shift
    stem="heredoc-replace_1.0.0_darwin_$architecture"
    archive="$stem.tar.gz"
    candidate="$work/install-$architecture"
    mkdir "$candidate" "$candidate/project" "$candidate/state"
    manifest=$(awk -v name="$archive" '$2 == name {print}' "$assets/SHA256SUMS")
    test -n "$manifest"
    (cd "$assets"; printf '%s\n' "$manifest" | shasum -a 256 -c -)
    tar -xzf "$assets/$archive" -C "$candidate"
    PATH="$candidate/$stem:/usr/bin:/bin"
    XDG_STATE_HOME="$candidate/state"
    export PATH XDG_STATE_HOME

    sed -n '2,6p' "$source/examples/demo/write.request" >"$candidate/original"
    sed '2s/^timeout=30$/timeout=60/' "$candidate/original" >"$candidate/edited"
    cd "$candidate/project"
    test "$("$@" heredoc-replace --version)" = 'heredoc-replace v1.0.0'
    "$@" heredoc-replace write settings.txt --root . --input "$source/examples/demo/write.request" --agent
    cmp settings.txt "$candidate/original"
    "$@" heredoc-replace patch settings.txt --root . --input "$source/examples/demo/patch.request" --agent
    cmp settings.txt "$candidate/edited"
    "$@" heredoc-replace undo settings.txt --root . --agent
    cmp settings.txt "$candidate/original"
    printf 'macOS package verification passed: %s\n' "$architecture"
)

sw_vers
go version
printf 'Source: %s\n' "$expected_commit"
verify_package "$machine"
if [ "$machine" = arm64 ] && [ -f "$assets/heredoc-replace_1.0.0_darwin_amd64.tar.gz" ]; then
    if /usr/bin/arch -x86_64 /usr/bin/true 2>/dev/null; then
        verify_package amd64 /usr/bin/arch -x86_64
    else
        printf 'Intel package installation remains to be checked on Intel macOS or via Rosetta.\n'
    fi
fi

mkdir "$volume"
hdiutil create -quiet -size 512m -fs HFS+ -volname heredoc-release-check "$work/hfs.dmg"
hdiutil attach -quiet -nobrowse -owners on -mountpoint "$volume" "$work/hfs.dmg"
mounted=yes
diskutil info "$volume"
diskutil info "$volume" | grep -E '^[[:space:]]*Type \(Bundle\):[[:space:]]*hfs[[:space:]]*$'
mkdir -m 700 "$volume/t"
chgrp "$(id -gn)" "$volume/t"
export TMPDIR="$volume/t"
export GOTOOLCHAIN=local CGO_ENABLED=0 GOMAXPROCS=1

tests='^(TestReplaceUndoRetainsLastWrite|TestCreatedFileUndo|TestReplacementFaultOutcomes|TestRecoverInterruptedCreation|TestCheckAfterUnlock|TestConcurrentTargetUpdates|TestCreateCollisionPreservesOtherObject|TestUndoFailureClassification|TestPanicOutcome|TestRootSources|TestStdinFileIdentity|TestStateGitBoundary|TestBadRecordOrUndoMismatch|TestNoChangeResult|TestLockPrecedesMissingTarget|TestAdvisoryDiagnosticsPreserveFileAndUndo|TestSHA256ConditionRejectsStaleWholeWrites|TestSHA256ConditionUsesRawBytesAndPreservesUndo|TestInputTimeoutIsBeforeWritesAndPreservesUndo|TestInputTimeoutStillRequiresCompleteValidRequest|TestPatchAndReplaceAlias)$'

cd "$source"
nice -n 19 go test -p 1 -parallel 1 -count=1 -timeout 8m -v -run "$tests" ./e2e
nice -n 19 go test -p 1 -parallel 1 -count=1 -tags myedit_long -timeout 8m -v -run '^TestLongDefaultLockWait$' ./e2e
nice -n 19 go test -p 1 -parallel 1 -count=1 -tags myedit_long -timeout 8m -v -run '^TestLongReplacementVisibility$' ./internal/safety

cd "$source"
unset TMPDIR
hdiutil detach "$volume"
mounted=no
printf 'HFS+ safety verification passed.\n'
