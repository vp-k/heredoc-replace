stub="$1"; out="$2"
echo "--- MSYS conversion of remote-looking paths"
"$stub" replace /work/a.py --input /work/req.txt | head -2
MSYS_NO_PATHCONV=1 "$stub" replace /work/a.py --input /work/req.txt | head -2
"$stub" replace //work/a.py | head -1
echo "--- heredoc bytes and exit code"
STUB_EXIT=10 "$stub" write a.py <<'MYEDIT_T9K2'
@@@ WRITE t9k2
hi
@@@ DONE t9k2
@@@ END t9k2 ✓
MYEDIT_T9K2
echo "exit=$?"
echo "--- exit code lost behind a pipe"
STUB_EXIT=10 "$stub" write a.py --input "$out/../req_t9k2.txt" | tail -1
echo "exit_after_pipe=$? pipestatus=${PIPESTATUS[0]}"
echo "--- delimiter inside the body"
"$stub" write a.py <<'EOF_X' | tail -1
@@@ WRITE t9k2
EOF_X
echo INJECTED-LINE-RAN
@@@ DONE t9k2
EOF_X
echo "--- end"
