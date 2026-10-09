"""Проверки документации T-80; не запускает код сервиса."""
from pathlib import Path
from urllib.parse import unquote
import json,re,hashlib,zipfile,subprocess
E=Path(__file__).resolve().parent;R=E.parents[4];Q=E.parents[1]
def sha(b):return hashlib.sha256(b).hexdigest()
def safe(p):
 assert p.is_relative_to(R)
 assert not any(x=='.idea' or x=='.env' or x.startswith('.env.') for x in p.parts)
def links(p,s):
 n=0
 for target in re.findall(r'\]\(([^\n]+?)\)',s):
  target=unquote(target.strip('<>'))
  if '://' in target or '{' in target:continue
  name,_,frag=target.partition('#');dest=(p.parent/name).resolve() if name else p
  safe(dest);assert dest.exists(),(str(p.relative_to(R)),target)
  n+=1
 return n
contracts=sorted((R/'spec/contracts').glob('*/r01.md'));assert len(contracts)==18
ids=set();counts={};link_count=0
for p in contracts:
 s=p.read_text();norms=re.findall(r'^#{2,3} ([A-Z]+-(?:REQ|AC|CON)-\d{3})\b',s,re.M)
 assert norms and len(norms)==len(set(norms)),p
 assert not ids&set(norms);ids.update(norms)
 req=[x for x in norms if '-REQ-' in x];ac=[x for x in norms if '-AC-' in x];con=[x for x in norms if '-CON-' in x]
 assert len(req)==len(ac) and con,p
 for x in req:assert x.replace('-REQ-','-AC-') in ac
 link_count+=links(p,s);counts[p.parent.name]={'REQ':len(req),'AC':len(ac),'CON':len(con),'sha256':sha(p.read_bytes())}
# Пересекающиеся тела WIP сохранены, вставка единственная.
mp=json.loads((E/'pointer-map.json').read_text())
with zipfile.ZipFile(E/'pointer-before.zip') as z:
 for row in mp:
  p=R/row['path'];s=p.read_text();clean=re.sub(r'\n<!-- T80 ownership pointer -->.*?<!-- /T80 ownership pointer -->\n','',s,flags=re.S)
  assert clean.encode()==z.read(row['path']),row['path']
  block=s[s.index('<!-- T80 ownership pointer -->'):s.index('<!-- /T80 ownership pointer -->')]
  link_count+=links(p,block)
  assert 'До включения полного пакета' in block and 'Неперенесённые обязанности' in block
# Кандидаты не опубликованы в T, базовый ref и stash сохранены.
T='c13fd5ea230c6e2404ee330573c98f847769ed2e';B='1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8'
def git(*a):return subprocess.check_output(['git','-C',str(R),*a],text=True).strip()
assert git('rev-parse','refs/heads/master')==T
assert git('rev-parse','refs/t80/baseline')==B
assert git('cat-file','-t','4723c1317425f9a2a9156b5454a90301194a2959')=='commit'
assert not git('ls-tree','-r','--name-only',T,'spec/contracts/identity/r01.md')
for p in [R/'.claude/promts/task_flow.md',R/'.claude/promts/short-task-flow.md']:
 s=p.read_text();assert 'Изолированная работа и передача завершённого этапа' not in s
 assert 'промежуточный отчёт' in s or 'краткий отчёт' in s
# GAP имеют уникальные стабильные заголовки.
gaps=re.findall(r'^#{2,3} (GAP-[A-Z-]+-\d+)\b',(Q/'requirements_discrepancies.md').read_text(),re.M)
assert len(gaps)==len(set(gaps));assert len(gaps)>90
# Наличие каждого этапа с фактическим evidence; старые снимки читаем, не перезаписываем.
for n in range(1,21):
 p=Q/f'checkpoint_phase-{n}.md'
 assert p.exists() and 'COMPLETE' in p.read_text(),n
results={'evidence_id':'EV-FINAL-STRUCTURE-001','result':'PASS','contracts':counts,'normative_ids':len(ids),'gap_count':len(gaps),'pointer_files':len(mp),'links_checked':link_count,'runtime':'NOT_RUN','scope':'ID/адреса, сохранение WIP, B/T/stash, завершённые checkpoint; смысловое покрытие — review.md и доменные semantic-review'}
(E/'structure-result.json').write_text(json.dumps(results,ensure_ascii=False,indent=2)+'\n')
print('Final document structure PASS:',len(contracts),'domains,',len(ids),'IDs,',len(gaps),'GAP,',link_count,'links')
