req="$1"; c=myedit-probe06
echo "--- git bash: docker exec -i with < file"
MSYS_NO_PATHCONV=1 docker exec -i $c stub replace /work/a.py < "$req" | grep -E '^(arg1|src|40)'
echo "--- git bash: remote path without MSYS_NO_PATHCONV"
docker exec -i $c stub replace /work/a.py --input /work/req_t9k2.txt < /dev/null | grep -E '^(arg1|arg3|src|read)'
echo "--- git bash: docker exec without -i, with < file"
MSYS_NO_PATHCONV=1 docker exec $c stub replace /work/a.py < "$req" | grep -E '^src'
echo "--- git bash: docker exec -it from a non-terminal"
MSYS_NO_PATHCONV=1 docker exec -it $c stub replace /work/a.py < "$req" 2>&1 | head -3
echo "exit=${PIPESTATUS[0]}"
echo "--- git bash: exit code passthrough"
MSYS_NO_PATHCONV=1 docker exec -e STUB_EXIT=12 $c stub x > /dev/null
echo "exit=$?"
