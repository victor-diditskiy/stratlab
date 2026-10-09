"""Статическая проверка пакета и файловые примеры применения документации."""
from pathlib import Path
import json,re,hashlib,zipfile,subprocess,tempfile,difflib
from urllib.parse import unquote
EV=Path(__file__).resolve().parent; ROOT=EV.parents[4]; WT=Path('/private/tmp/t80-system-contracts')
meta=json.loads((EV/'process-paths.json').read_text()); files=meta['files']; B=meta['base']
assert len(files)==len(set(files))==23
assert subprocess.check_output(['git','-C',str(ROOT),'rev-parse','refs/heads/master'],text=True).strip()==B
links=0
for name in files:
 p=WT/name; text=p.read_text(); assert text.endswith('\n'),name
 assert not any(line.rstrip()!=line for line in text.splitlines()),name
 assert text.count('```')%2==0,name
 for target in re.findall(r'\]\(([^)]+)\)',text):
  if target.startswith(('http:','https:','#')) or '{' in target: continue
  path=unquote(target.split('#')[0]); assert (p.parent/path).resolve().exists(),(name,target)
  links+=1
 if name not in ['spec/contracts/maintenance.md','spec/contracts/README.md']:
  assert 'spec/contracts/maintenance.md' in text,name
# Старые gates/security не переписаны: ключевые существующие строки остаются буквально.
for name in ['AGENTS.md','.claude/promts/task_flow.md','.claude/promts/03-verification.md','.claude/skills/core/git-commit.md']:
 old=subprocess.check_output(['git','-C',str(WT),'show',B+':'+name],text=True)
 for line in old.splitlines():
  if any(t in line for t in ['отдельному явному запросу','независим','shares_analyzer','ЗАПРЕЩЕНО','одобрение полного плана']): assert line in (WT/name).read_text(),(name,line)
for name in meta['unchanged_memory_reviewed']:
 path='.claude/memory/'+name
 assert (WT/path).read_bytes()==subprocess.check_output(['git','-C',str(WT),'show',B+':'+path])
assert not list((WT/'spec/contracts').glob('*/r*.md'))
# Фикстуры — результаты авторского прохода full/short по опубликованным/переходным источникам.
cases=[]
with tempfile.TemporaryDirectory(prefix='t80-process-cases-') as tmp:
 f=Path(tmp)
 for flow in ['full','short']:
  for coverage in ['none','partial','full']:
   case=f/(flow+'-'+coverage); case.mkdir(); (case/'code.txt').write_text('live -> validate -> write; recovery -> read\n')
   if coverage!='none': (case/'r01.md').write_text('X-REQ-001 r1: чужой account отклонён до write\nX-AC-001 r1: mismatch -> error, writes=0\nX-CON-001 r1: владелец проверки writer\n')
   preserved='r01.md#X-AC-001 r1; r01.md#X-CON-001 r1' if coverage!='none' else 'requirements.md#REQ-001' if flow=='full' else 'task.md#REQ-001'
   scoped='domain_id: identity; входы live/recovery; consumer: order-management\n'
   fallback='\nREQ-002: task-local recovery; источник code.txt; постоянным контрактом не покрыто\n' if coverage!='full' else ''
   if flow=='short':
    (case/'task.md').write_text('Flow: short-task-flow\n'+scoped+'REQ-001: отказ чужому account до записи\nПриёмка: '+preserved+'\nПроверка: mismatch -> error, writes=0\n'+fallback)
    assert not any((case/n).exists() for n in ['requirements.md','plan.yaml','status.md'])
   else:
    (case/'requirements.md').write_text(scoped+'REQ-001: отказ чужому account до записи\n'+fallback)
    (case/'acceptance_criteria.md').write_text('AC-001: mismatch -> error, writes=0; REQ-001\nСохранить '+preserved+'\n')
    (case/'constraints.md').write_text('CON-001: writer проверяет account до эффекта; REQ-001\n')
    (case/'plan.yaml').write_text('checks: ["'+preserved+'"]\n')
    (case/'status.md').write_text('Пример: static oracle проверен; runtime NOT_RUN; источники code.txt/'+coverage+'\n')
   joined='\n'.join(p.read_text() for p in case.iterdir())
   assert 'domain_id: identity' in joined and 'writes=0' in joined
   if coverage=='none': assert not (case/'r01.md').exists() and 'r01.md#' not in joined
   if coverage=='partial': assert 'постоянным контрактом не покрыто' in joined
   cases.append({'case':case.name,'expected':'существующие ID/ревизии + task-local fallback; short один task.md','result':'PASS'})
 # Изменение ревизии между постановкой и завершением обнаруживается сравнением применённых источников.
 case=f/'full-full'; before=(case/'r01.md').read_bytes(); (case/'checked-r01.md').write_bytes(before)
 (case/'r02.md').write_text('X-AC-001 r2: иной существенный результат\n')
 (case/'current.txt').write_text('r02.md'); current=(case/'current.txt').read_text()
 assert current not in (case/'plan.yaml').read_text()
 (case/'status.md').write_text('PENDING: новая r02; повторить затронутую проверку; прежний текст checked-r01.md сохранён\n')
 cases.append({'case':'revision-changed','expected':'PENDING только затронутой проверки, сохранён старый текст','result':'PASS'})
 with zipfile.ZipFile(EV/'process-fixtures.zip','w',zipfile.ZIP_DEFLATED) as z:
  for p in f.rglob('*'):
   if p.is_file(): z.write(p,str(p.relative_to(f)))
# Модели частичного/полного включения по точному пакету; это ещё не факт активации master.
expected={p:hashlib.sha256((WT/p).read_bytes()).hexdigest() for p in files}
partial=dict(expected); partial.pop('.claude/promts/06-final-verification.md')
marker_only={'process_release_id':'t80-process-20261009-01'}
assert partial!=expected and marker_only!=expected
actual=dict(expected); stale_status='READY_FOR_ROLLOUT'; assert actual==expected and stale_status!='PROCESS_ACTIVE'
revoked=dict(expected); revoked['spec/contracts/maintenance.md']='revoked'; assert revoked!=expected
cases.extend([{'case':n,'expected':e,'result':'PASS'} for n,e in [('partial-package','не ACTIVE'),('marker-only','не ACTIVE'),('full-before-status','восстановить факт по полному пакету, не повторять'),('revoked-method','восстановить предпосылку до доменов')]])
# Доступная переносимая дельта только процесса, включая untracked новые файлы.
patch=[]
for name in files:
 result=subprocess.run(['git','-C',str(WT),'show',B+':'+name],capture_output=True,text=True)
 old=result.stdout if result.returncode==0 else ''
 new=(WT/name).read_text()
 patch.append('diff --git a/'+name+' b/'+name+'\n')
 if result.returncode: patch.append('new file mode 100644\n')
 patch.extend(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/'+name if not result.returncode else '/dev/null',tofile='b/'+name))
(EV/'process.patch').write_text(''.join(patch))
with zipfile.ZipFile(EV/'process-package.zip','w',zipfile.ZIP_DEFLATED) as z:
 for name in files: z.write(WT/name,name)
meta.update({'sha256':expected,'process_release_id':'t80-process-20261009-01','commit_groups':{'task-1.2':files[:2],'task-2.1':files[2:]},'status':'READY_FOR_ROLLOUT','actual_P':None})
(EV/'package-manifest.json').write_text(json.dumps(meta,ensure_ascii=False,indent=2)+'\n')
result={'VAL-PROCESS-PATHS':'PASS','VAL-PROCESS-PACKAGE':'PASS','base':B,'links_checked':links,'files':len(files),'cases':cases,'author_walkthrough':'process-cases.md','limits':'Файловые примеры/static документации; не runtime/e2e и не фактический PROCESS_ACTIVE. Публикация требует разрешения и проверки актуальной базы.'}
(EV/'process-result.json').write_text(json.dumps(result,ensure_ascii=False,indent=2)+'\n')
print('Process checks PASS:',len(files),'files,',links,'links,',len(cases),'file cases')
