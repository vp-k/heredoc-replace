#!/usr/bin/env bash
source tools/ci/volume-common.sh

mounted=0
cleanup() {
    if [ "$mounted" -eq 1 ]; then hdiutil detach "$mountpoint" || return; fi
    rm -rf -- "$work"
}
trap cleanup EXIT
for filesystem in APFS HFS+; do
    image="$work/$filesystem.dmg"
    if ! hdiutil create -quiet -size 128m -fs "$filesystem" -volname "myedit-$filesystem" "$image"; then
        printf 'manual_required=%s (hdiutil create failed)\n' "$filesystem"
        continue
    fi
    if ! hdiutil attach -quiet -nobrowse -owners on -mountpoint "$mountpoint" "$image"; then
        printf 'manual_required=%s (hdiutil attach failed)\n' "$filesystem"
        continue
    fi
    mounted=1
    diskutil info "$mountpoint"
    test_volume "$filesystem" supported
    hdiutil detach "$mountpoint"
    mounted=0
done
