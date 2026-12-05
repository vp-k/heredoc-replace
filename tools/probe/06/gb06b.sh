stub="$1"
echo "--- --input=/tmp form"
"$stub" write a.py --input=/tmp/x.txt | head -3
echo "--- <<- strips tabs"
"$stub" write a.py <<-'MYEDIT_T9K2' | grep -E "^(src|0000)"
	indented
	MYEDIT_T9K2
