stub="$1"
echo "--- forward slash drive path"
"$stub" write a.py --input=E:/tmp/x.txt | grep '^arg2'
echo "--- unquoted backslash drive path"
"$stub" write a.py --input=E:\tmp\x.txt | grep '^arg2'
echo "--- single-quoted backslash drive path"
"$stub" write a.py '--input=E:\tmp\x.txt' | grep '^arg2'
echo "--- unquoted heredoc expands"
HOME_X=expanded
"$stub" write a.py <<MYEDIT_U1 | grep -E '^(src|0000)'
$HOME_X `echo cmd`
MYEDIT_U1
echo "--- quoted heredoc keeps"
"$stub" write a.py <<'MYEDIT_Q1' | grep -E '^(src|0000)'
$HOME_X `echo cmd`
MYEDIT_Q1
