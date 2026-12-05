exe="$1"; out="$2"
"$exe" "$out/gb_ascii.bin" <<'MYEDIT_9F2C'
@@@ WRITE 9f2c
hello
@@@ DONE 9f2c
@@@ END 9f2c ✓
MYEDIT_9F2C
"$exe" "$out/gb_korean.bin" <<'MYEDIT_9F2C'
@@@ OLD 9f2c
한a
@@@ NEW 9f2c
한b
@@@ DONE 9f2c
@@@ END 9f2c ✓
MYEDIT_9F2C
