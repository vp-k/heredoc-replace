import sys, re
p = sys.argv[1]
t = open(p, encoding='utf-8', newline='').read()
lines = t.split('\n')
i = lines.index('### 블록')
j = lines.index('```text', i)
k = lines.index('```', j + 1)
block = lines[j + 1:k]
a = lines.index('### 덧붙임 줄')
b = lines.index('### 시험 기대 행동')
adds = []
for l in lines[a:b]:
    if l.startswith('| ') and not l.startswith('| 환경') and not l.startswith('|---'):
        cells = [c.strip() for c in l.strip('|').split(' | ')]
        m = re.fullmatch(r'`(.*)`', cells[1])
        adds.append((cells[0], m.group(1)))
def cnt(ls):
    return len(ls), len('\n'.join(ls))
print('base', cnt(block))
for name, s in adds:
    print('+', name, cnt(block + [s]), 'addlen', len(s))
print('all', cnt(block + [s for _, s in adds]))
print('max block line', max(len(l) for l in block))
print('CR', t.count('\r'), 'BOM', t.startswith('\ufeff'))
