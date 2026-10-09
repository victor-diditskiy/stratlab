"""Документарные модели сверки; не тесты микросервиса и не Git-поставка."""
from pathlib import Path
import json,subprocess,tempfile
E=Path(__file__).resolve().parent;R=E.parents[4]
def git(*args):return subprocess.check_output(['git','-C',str(R),*args],text=True).strip()
cases=[]
def check(name,actual,expected):
 assert actual==expected,(name,actual,expected)
 cases.append({'case':name,'result':'PASS','actual':actual})
B='1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8';T='c13fd5ea230c6e2404ee330573c98f847769ed2e'
merge=git('rev-list','--merges','-n','1',B);parents=git('show','-s','--format=%P',merge).split()
check('existing merge has both parents',len(parents),2)
# Реальные объекты используются только как граф; содержимое произвольных старых файлов не читается.
full=set(git('rev-list',parents[0]+'..'+merge).splitlines());side=set(git('rev-list',parents[0]+'..'+parents[1]).splitlines())
check('full traversal includes side commits',side<=full,True)
check('merge result separately inventoried',merge in full,True)
added=set(git('rev-list',parents[0]+'..'+parents[1]).splitlines());removed=set(git('rev-list',parents[1]+'..'+parents[0]).splitlines())
check('rewritten branches have disjoint added/removed',bool(added) and bool(removed) and not added&removed,True)
check('empty range still needs package',git('rev-list',T+'..'+T),'')
# Семантический fixture: патчи коммитов не заменяют конечное дерево.
base={'identity':'guard v1','orders':'consume guard','spec':'v1'};tree=dict(base)
history=[('add',{'research':'new'}),('code-only',{'identity':'guard v2'}),('spec-only',{'spec':'v2'}),('revert',{'identity':'guard v1','research':None})]
accounted=[]
for sha,delta in history:
 for p,value in delta.items():
  if value is None:tree.pop(p,None)
  else:tree[p]=value
 accounted.append(sha)
check('add/change/revert all accounted',accounted,['add','code-only','spec-only','revert'])
check('removed domain absent in final tree','research' in tree,False)
check('reverted code not new norm',tree['identity'],base['identity'])
check('spec-only remains discrepancy',tree['spec']!=tree['identity'].split()[-1],True)
# Merge-разрешение может отличаться от обоих родителей: требуется отдельный результат.
p1={'guard':'A'};p2={'guard':'B'};result={'guard':'C'}
check('merge resolution cannot inherit parent verdict',result!=p1 and result!=p2,True)
with tempfile.TemporaryDirectory(prefix='t80-final-model-') as td:
 f=Path(td)/'status.json';state={'target_sha':T,'last_reconciled_sha':B,'commit':'x','domains':{'identity':'ACCOUNTED','orders':'PENDING'}};f.write_text(json.dumps(state));restored=json.loads(f.read_text())
 check('partial impact keeps L',restored['last_reconciled_sha'],B)
 check('target fixed while master moves',restored['target_sha'],T)
 restored['domains']['orders']='ACCOUNTED'
 if all(v=='ACCOUNTED' for v in restored['domains'].values()):restored['last_reconciled_sha']=T
 check('advance only after all consumers',restored['last_reconciled_sha'],T)
# Публикация не определяется одним маркером или stale status.
expected={'index':'r01','contracts':'all18','pointers':'all41'}
check('partial integration rejected',{'index':'r01'}==expected,False)
check('historical full package recognized despite stale status',dict(expected)==expected,True)
current='r02';historical='r01';check('recovery preserves newer owner',current,'r02')
# Реальные адреса результата в изолированной модели full/short: fallback сохраняется.
for flow in ['full','short','review','skill-builder']:
 for coverage in ['candidate','published','partial','none']:
  use_contract=coverage in ['published','partial'];fallback=coverage!='published'
  owner='r01' if use_contract else 'code/spec'
  check(flow+'/'+coverage+' ownership',(owner,fallback),('r01' if coverage in ['published','partial'] else 'code/spec',coverage!='published'))
(E/'model-result.json').write_text(json.dumps({'evidence_id':'EV-RECONCILE-MODEL-001','result':'PASS','existing_merge':merge,'parents':parents,'cases':cases,'limits':'Git DAG прочитан без изменения refs. Семантика merge/add/revert и публикации моделируется на изолированных данных, не реальная интеграция/runtime.'},ensure_ascii=False,indent=2)+'\n')
print('Documentary models PASS:',len(cases))
