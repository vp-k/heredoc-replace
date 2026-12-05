#!/usr/bin/env bash
source tools/ci/volume-common.sh

mounted=0
cleanup() {
    if [ "$mounted" -eq 1 ]; then sudo umount "$mountpoint" || return; fi
    rm -rf -- "$work"
}
trap cleanup EXIT

for kind in ext2 ext3 ext4 xfs btrfs vfat exfat; do
    image="$work/$kind.img"
    truncate -s 400M "$image"
    case "$kind" in
        ext[234]) "mkfs.$kind" -F "$image" ;;
        xfs|btrfs) "mkfs.$kind" -f "$image" ;;
        vfat|exfat) "mkfs.$kind" "$image" ;;
    esac
    if [[ "$kind" = vfat || "$kind" = exfat ]]; then
        sudo mount -o "loop,uid=$(id -u),gid=$(id -g)" "$image" "$mountpoint"
        want=unsupported
    else
        sudo mount -o loop "$image" "$mountpoint"
        sudo chown "$(id -u):$(id -g)" "$mountpoint"
        want=supported
    fi
    mounted=1
    findmnt --target "$mountpoint"
    test_volume "$kind" "$want"
    sudo umount "$mountpoint"
    mounted=0
    rm -- "$image"
done

sudo mount -t tmpfs -o "uid=$(id -u),gid=$(id -g),mode=0700" tmpfs "$mountpoint"
mounted=1
findmnt --target "$mountpoint"
test_volume tmpfs supported
sudo umount "$mountpoint"
mounted=0

mkdir "$work/lower" "$work/upper" "$work/overlay"
sudo mount -t overlay -o "lowerdir=$work/lower,upperdir=$work/upper,workdir=$work/overlay" overlay "$mountpoint"
mounted=1
findmnt --target "$mountpoint"
test_volume overlay unsupported
sudo umount "$mountpoint"
mounted=0

mkdir "$work/bind-source"
sudo mount --bind "$work/bind-source" "$mountpoint"
mounted=1
findmnt --target "$mountpoint"
test_volume bind supported
