"""Проверки refs на существующих Git-объектах; новые коммиты не создаются."""
from pathlib import Path
import subprocess,tempfile,json
EV=Path(__file__).resolve().parent; ROOT=EV.parents[4]
B='1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8'
def run(cwd,*args,ok=True):
 r=subprocess.run(['git','-C',str(cwd),*args],capture_output=True,text=True)
 if ok: assert r.returncode==0,(args,r.stderr)
 return r
record=[]
def check(name,expected,actual):
 assert expected==actual,(name,expected,actual)
 record.append({'case':name,'expected':expected,'actual':actual,'result':'PASS'})
objects=run(ROOT,'rev-parse','--git-path','objects').stdout.strip(); objects=(ROOT/objects).resolve()
parent=run(ROOT,'rev-parse',B+'~3').stdout.strip(); moved=run(ROOT,'rev-parse',B+'~2').stdout.strip()
with tempfile.TemporaryDirectory(prefix='t80-git-safety-') as td:
 repo=Path(td)/'refs'; repo.mkdir(); run(repo,'init','--bare','-q')
 (repo/'objects/info/alternates').write_text(str(objects)+'\n')
 run(repo,'update-ref','refs/heads/master',parent)
 run(repo,'update-ref','refs/remotes/origin/master',parent)
 run(repo,'update-ref','refs/heads/package',B)
 # Движение базы между чтением и включением, фактический отказ CAS.
 run(repo,'update-ref','refs/heads/master',moved,parent)
 stale=run(repo,'update-ref','refs/heads/master',B,parent,ok=False)
 check('stale CAS действительно отклонён',True,stale.returncode!=0)
 check('отказ сохранил новую базу',moved,run(repo,'rev-parse','refs/heads/master').stdout.strip())
 run(repo,'update-ref','refs/heads/master',B,moved)
 check('один CAS включает многокоммитный пакет',B,run(repo,'rev-parse','refs/heads/master').stdout.strip())
 count=int(run(repo,'rev-list','--count',parent+'..'+B).stdout)
 check('в пакете несколько исходных коммитов',True,count>=2)
 check('local ref не публикует remote',parent,run(repo,'rev-parse','refs/remotes/origin/master').stdout.strip())
 # Отставший status не причина повторять update; факт смотрится в ref, старый CAS уже откажет.
 repeated=run(repo,'update-ref','refs/heads/master',B,moved,ok=False)
 check('повтор с прежней базой отклонён',True,repeated.returncode!=0)
 # Проверка обслуживаемого worktree: Git сам отказывает при пересечении checkout с WIP.
 working=Path(td)/'working'; working.mkdir(); run(working,'init','-q')
 (working/'.git/objects/info/alternates').write_text(str(objects)+'\n')
 new='97281fb8c167227b2de24ee12eadbc2cc244d0ac'
 old=run(ROOT,'rev-parse',new+'^').stdout.strip()
 run(working,'update-ref','refs/heads/master',old); run(working,'symbolic-ref','HEAD','refs/heads/master')
 run(working,'config','core.sparseCheckout','true')
 (working/'.git/info/sparse-checkout').write_text('/.claude/promts/task_flow.md\n')
 run(working,'read-tree','-mu','HEAD')
 file=working/'.claude/promts/task_flow.md'; file.write_text(file.read_text()+'\nWIP fixture\n'); before=file.read_bytes()
 failed=run(working,'merge','--ff-only',new,ok=False)
 check('ff-only с пересекающимся WIP отказывает',True,failed.returncode!=0)
 check('WIP сохранён при отказе',True,file.read_bytes()==before)
 check('обслуживаемый ref при отказе не продвинут',old,run(working,'rev-parse','HEAD').stdout.strip())
 # Адресное сохранение/восстановление WIP без stash и полного checkout; только fixture.
 saved=Path(td)/'wip.txt'; saved.write_bytes(before)
 file.write_bytes(run(working,'show',old+':.claude/promts/task_flow.md').stdout.encode())
 run(working,'merge','--ff-only',new)
 check('ff-only обновил и индекс и worktree',new,run(working,'rev-parse','HEAD').stdout.strip())
 new_text=file.read_text(); file.write_text(new_text+'\nWIP fixture\n')
 check('WIP наложен поверх новой версии',True,file.read_text().startswith(new_text) and file.read_text().endswith('WIP fixture\n'))
 check('исходный WIP доступен отдельно',True,saved.read_bytes()==before)
 # Более новая версия после исторической поставки: подтверждаем предка без отката текущего ref.
 run(repo,'update-ref','refs/heads/history',new)
 run(repo,'update-ref','refs/heads/history',B,new)
 check('историческая поставка найдена среди предков',True,run(repo,'merge-base','--is-ancestor',new,B,ok=False).returncode==0)
 historical=run(repo,'show',new+':.claude/promts/task_flow.md').stdout
 check('исторический текст доступен после новой версии',True,'Task Flow Orchestrator' in historical)
 check('восстановление факта не откатывает новый ref',B,run(repo,'rev-parse','refs/heads/history').stdout.strip())
result={'validation_id':'VAL-GIT-SAFETY','result':'PASS','existing_objects':[parent,moved,B,old,new],'cases':record,'limits':'Изолированные refs/checkout; actual master не менялся, новые коммиты не создавались. Для обслуживаемого master выбран ff-only в отдельно согласуемом окне без движения ref/пересекающегося WIP; прямой CAS master в обход worktree не применяется.'}
(EV/'git-safety-result.json').write_text(json.dumps(result,ensure_ascii=False,indent=2)+'\n')
print('VAL-GIT-SAFETY PASS:',len(record),'cases')
