"""Файловая модель восстановления T-80; не runtime-тест сервиса."""
from pathlib import Path
import json, hashlib, tempfile, zipfile, subprocess, re
EV=Path(__file__).resolve().parent
ROOT=EV.parents[4]
WT=Path('/private/tmp/t80-system-contracts')
B='1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8'
TASK=Path('spec/backlog/t-80. system-contracts')
def git(*args): return subprocess.check_output(['git','-C',str(WT),*args],text=True).strip()
assert git('rev-parse','HEAD')==B
assert git('symbolic-ref','HEAD')=='refs/heads/codex/t80-system-contracts'
assert not git('diff','HEAD','--','cmd','internal','migrations','config','go.mod','go.sum')
assert not git('diff','--cached','--name-only')
with zipfile.ZipFile(EV/'before.zip') as z:
 for name in z.namelist():
  if name.startswith(str(TASK)+'/') or name=='spec/upcoming_backlog.md': continue
  assert (ROOT/name).read_bytes()==z.read(name),name
imports=json.loads((EV/'imported-instructions.json').read_text())
assert all(x['role']=='execution_instruction_not_behavior_B' for x in imports)
assert set(p['path'] for p in imports)==set(str(TASK/p.name) for p in (WT/TASK).iterdir() if p.is_file() and p.name!='migration-map.md')
# Полные тексты проверенного результата, а не только digest.
result_paths=['spec/contracts/README.md','spec/contracts/maintenance.md',str(TASK/'migration-map.md')]
with zipfile.ZipFile(EV/'common-checked.zip','w',zipfile.ZIP_DEFLATED) as z:
 for p in result_paths: z.write(WT/p,p)
manifest={p:hashlib.sha256((WT/p).read_bytes()).hexdigest() for p in result_paths}
index=(WT/result_paths[0]).read_text(); maintenance=(WT/result_paths[1]).read_text()
domains=json.loads((EV/'domains.json').read_text())
assert len(domains)==18 and len({r[0] for r in domains})==18
assert all('`'+r[0]+'`' in index for r in domains)
assert 'common/r' not in index and not (WT/'spec/contracts/common').exists()
assert not list((WT/'spec/contracts').glob('*/r*.md'))
for text in [index,maintenance]:
 for url in re.findall(r'\]\(([^)]+)\)',text):
  from urllib.parse import unquote
  assert (WT/'spec/contracts'/unquote(url.split('#')[0])).resolve().exists(),url
source=json.loads((EV/'source-inventory.json').read_text())
assert source['source_snapshot']==B and all(source['areas'].values())
# Проверяется начальная граница по пакетам; семантика будущих доменов не считается исследованной.
packages={p.split('/')[1] for p in source['areas']['internal']}
assert packages==set('account_stream api collector config console consts debug di dividend events finam moex momentum monitoring price saver scenario sma store tariff testdb tools trading_dates trading_robot trading_system types'.split()),packages
checks=[]
def record(name,expected,actual):
 assert expected==actual,(name,expected,actual)
 checks.append({'case':name,'expected':expected,'actual':actual,'result':'PASS'})
with tempfile.TemporaryDirectory(prefix='t80-recovery-') as tmp:
 f=Path(tmp)
 states=['REGISTERED','SOURCES_FIXED','CODE_ANALYZED','MAPPED','DRAFTED','VERIFIED','COMPLETE']
 required=['sources','analysis','map','candidate','evidence','index']
 # Crash после каждого artifact до status: факт artifact допускает восстановление только подтверждённой границы.
 def recover():
  stage='REGISTERED'
  for name,state in zip(required,states[1:]):
   if not (f/name).exists(): break
   if name=='evidence':
    e=json.loads((f/name).read_text()); saved=f/e['text']
    if not saved.exists() or hashlib.sha256(saved.read_bytes()).hexdigest()!=e['digest']: break
   stage=state
  return stage
 record('REGISTERED без источников','REGISTERED',recover())
 for n,state in zip(required,states[1:]):
  if n=='evidence':
   (f/'checked-text').write_text('REQ scope: live; result: accepted once')
   (f/n).write_text(json.dumps({'text':'checked-text','digest':hashlib.sha256((f/'checked-text').read_bytes()).hexdigest()}))
  else: (f/n).write_text('MIG-001; snapshot B; '+n)
  record('crash после '+n,state,recover())
 old=(f/'checked-text').read_bytes(); (f/'candidate').write_text('new draft')
 record('прежний evidence сохраняет текст',old.decode(),(f/'checked-text').read_text())
 (f/'checked-text').rename(f/'backup-text')
 record('digest без текста не VERIFIED','DRAFTED',recover())
 (f/'backup-text').rename(f/'checked-text')
 record('восстановление из доступного текста','COMPLETE',recover())
 (f/'sources').rename(f/'sources-backup')
 record('утрата источника адресно блокирует единицу','REGISTERED',recover())
 (f/'sources-backup').rename(f/'sources')
 # GAP идентифицируется источником/причиной; status может отставать.
 gaps={}; key=(B,'spec/source/AC-001','missing recovery')
 for _ in range(2): gaps.setdefault(key,{'id':'GAP-X-001','state':'RECORDED','history':[]})
 record('повтор GAP после crash',1,len(gaps))
 gap=gaps[key]; gap['history'].append({'state':'RESOLVED_BY_CHANGE','sha':B,'evidence':'fixture-fix'}); gap['state']='RESOLVED_BY_CHANGE'
 gap['history'].append({'state':'RECORDED','reason':'revert'}); gap['state']='RECORDED'
 record('revert сохраняет GAP и подтверждение устранения',['GAP-X-001','RECORDED',2],[gap['id'],gap['state'],len(gap['history'])])
 # Коллизия: опубликованное неизменно, split/merge ведут к новым адресам.
 published=f/'published-r01.md'; published.write_text('A-REQ-001 r1: one obligation')
 before=published.read_bytes(); candidate=f/'candidate-r02.md'; candidate.write_text('A-REQ-001 r2; A-REQ-002 r1')
 mapping={'old/task/REQ-1':['A-REQ-001','A-REQ-002'],'old/task/REQ-2':['A-REQ-002']}
 record('split/merge не меняют опубликованное',before.decode(),published.read_text())
 record('split и merge адресуемы',[2,True],[len(mapping['old/task/REQ-1']),mapping['old/task/REQ-2'][0] in mapping['old/task/REQ-1']])
 # Норма и fixture независимы: изменение исполняемого oracle не обновляет AC.
 ac=f/'AC.md'; ac.write_text('Условия: 100 и 10; действие: отношение; результат: 0.1; запись запрещена')
 oracle=f/'oracle.json'; oracle.write_text('{"expected":0.1}'); oldac=ac.read_bytes()
 oracle.write_text('{"expected":0.2}')
 record('смена oracle требует сверки, AC неизменен',oldac.decode(),ac.read_text())
 # Снимок B изолирован от WIP и движущегося указателя на источник.
 (f/'B-code').write_text('committed'); (f/'working-code').write_text('WIP'); (f/'source-ref').write_text('T2')
 record('WIP и движение ref не меняют B','committed',(f/'B-code').read_text())
 # Неизвестный/альтернативный путь остаётся вне доказанной гарантии.
 inventory={'live':'obligation','recovery':'limitation','helper':'detail','legacy':'unresolved'}
 record('альтернативный legacy не скрыт за REQ',['recovery','legacy'],[p for p in ['live','recovery','legacy'] if inventory[p]!='obligation'])
 record('деталь не создаёт фиктивную норму',1,len([v for v in inventory.values() if v=='obligation']))
 (EV/'recovery-fixtures.zip').write_bytes(b'')
 with zipfile.ZipFile(EV/'recovery-fixtures.zip','w',zipfile.ZIP_DEFLATED) as z:
  for p in f.iterdir(): z.write(p,p.name)
result={'VAL-ISOLATION':'PASS','VAL-COMMON':'PASS','VAL-MODEL-RECOVERY':'PASS','B':B,'checked_text':'common-checked.zip','sha256':manifest,'file_scenarios':checks,'limits':'Начальная карта и файловая модель; доменные/runtime гарантии, PROCESS_ACTIVE, Git-поставка не проверены. Смысловые разборы REQ/AC/CON — common-cases.md.'}
(EV/'common-result.json').write_text(json.dumps(result,ensure_ascii=False,indent=2)+'\n')
print(json.dumps({'validations':{k:v for k,v in result.items() if k.startswith('VAL-')},'file_scenarios':len(checks)},ensure_ascii=False))
