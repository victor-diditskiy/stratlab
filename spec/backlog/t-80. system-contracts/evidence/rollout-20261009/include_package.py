"""Одобренное локальное ff-only с адресным сохранением WIP; push отсутствует."""
from pathlib import Path
import subprocess,json,zipfile,hashlib,datetime,os
OUT=Path(__file__).resolve().parent; ROOT=OUT.parents[4]; EV=OUT.parent/'exec05-20261009'
m=json.loads((EV/'package-manifest.json').read_text()); c=json.loads((OUT/'commits.json').read_text()); B=m['base']; P=c['candidate_P']
def git(*a):
 r=subprocess.run(['git','-C',str(ROOT),*a],capture_output=True)
 if r.returncode: raise RuntimeError(r.stderr.decode())
 return r.stdout
assert git('rev-parse','refs/heads/master').decode().strip()==B
assert git('symbolic-ref','HEAD').decode().strip()=='refs/heads/master'
assert not git('diff','--cached','--name-only').strip()
assert git('rev-parse','refs/t80/baseline').decode().strip()==B
assert git('rev-parse','codex/t80-process-rollout').decode().strip()==P
for p,d in m['sha256'].items(): assert hashlib.sha256(git('show',P+':'+p)).hexdigest()==d,p
with zipfile.ZipFile(OUT/'wip-before.zip') as z:
 originals={p:z.read(p) for p in z.namelist()}
for p,v in originals.items(): assert (ROOT/p).read_bytes()==v,p
tracked=['.claude/promts/task_flow.md','.claude/promts/short-task-flow.md','.claude/skills/core/task-analysis.md']
untracked='.agents/skills/upcoming-backlog/SKILL.md'
overlays={}
for p in tracked:
 ours=OUT/'merge-ours.tmp'; base=OUT/'merge-base.tmp'; theirs=OUT/'merge-theirs.tmp'
 ours.write_bytes(git('show',P+':'+p)); base.write_bytes(git('show',B+':'+p)); theirs.write_bytes(originals[p])
 r=subprocess.run(['git','merge-file','-p',str(ours),str(base),str(theirs)],capture_output=True)
 assert r.returncode==0,(p,r.stdout.decode()); overlays[p]=r.stdout
 assert r.stdout==(EV/'wip-overlay'/p).read_bytes(),p
# Начало согласованного короткого интервала. Свежая сохранённая копия доступна до любых временных правок.
started=datetime.datetime.now(datetime.timezone.utc).isoformat()
pending={'operation':'ff-only-process-package','expected_base':B,'target':P,'started_utc':started,'state':'PENDING','wip_archive':'wip-before.zip','affected':tracked+[untracked]}
(OUT/'pending.json').write_text(json.dumps(pending,ensure_ascii=False,indent=2)+'\n')
changed=[]; failure=None
try:
 for p in tracked:
  (ROOT/p).write_bytes(git('show',B+':'+p)); changed.append(p)
 os.replace(ROOT/untracked,OUT/'held-upcoming-backlog.md'); changed.append(untracked)
 assert git('rev-parse','refs/heads/master').decode().strip()==B
 print(git('merge','--ff-only','codex/t80-process-rollout').decode())
 assert git('rev-parse','refs/heads/master').decode().strip()==P
 for p,d in m['sha256'].items(): assert hashlib.sha256((ROOT/p).read_bytes()).hexdigest()==d,p
except BaseException as e:
 failure=e
finally:
 head=git('rev-parse','HEAD').decode().strip()
 if head==B:
  for p in changed: (ROOT/p).write_bytes(originals[p])
 elif head==P:
  for p,v in overlays.items(): (ROOT/p).write_bytes(v)
 else:
  raise RuntimeError('Unexpected HEAD; WIP snapshots retained; do not overwrite unknown state')
 if failure is not None:
  pending['state']='FAILED_RESTORED'; pending['error']=str(failure)
  (OUT/'pending.json').write_text(json.dumps(pending,ensure_ascii=False,indent=2)+'\n')
  raise failure
assert not git('diff','--cached','--name-only').strip()
for p,v in overlays.items(): assert (ROOT/p).read_bytes()==v,p
for p,d in m['sha256'].items(): assert hashlib.sha256(git('show',P+':'+p)).hexdigest()==d,p
assert set(git('diff','--name-only',B,P).decode().splitlines())==set(m['files']+['CHANGELOG.md'])
assert (ROOT/untracked).read_bytes().startswith(originals[untracked].rstrip())
assert git('rev-parse','refs/t80/baseline').decode().strip()==B
finished=datetime.datetime.now(datetime.timezone.utc).isoformat(); pending.update(state='COMPLETE',finished_utc=finished)
(OUT/'pending.json').write_text(json.dumps(pending,ensure_ascii=False,indent=2)+'\n')
(OUT/'activation.json').write_text(json.dumps({'validation_id':'VAL-PROCESS-ACTIVE','result':'PASS','state':'PROCESS_ACTIVE','process_release_id':m['process_release_id'],'B':B,'P':P,'target_ref':'refs/heads/master','package_files':23,'changelog':'separate commit','wip_restored':tracked,'previous_untracked_skill':'included with original text preserved','root_index':'clean','push':'NOT_RUN','window_started_utc':started,'window_finished_utc':finished},ensure_ascii=False,indent=2)+'\n')
print('PROCESS_ACTIVE:',P,'WIP restored; no push')
