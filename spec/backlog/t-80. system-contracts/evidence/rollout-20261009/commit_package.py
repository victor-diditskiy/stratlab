from pathlib import Path
import subprocess,json,hashlib
OUT=Path(__file__).resolve().parent; EV=OUT.parent/'exec05-20261009'; WT=Path('/private/tmp/t80-process-rollout')
m=json.loads((EV/'package-manifest.json').read_text())
def git(*a):
 r=subprocess.run(['git','-C',str(WT),*a],capture_output=True,text=True)
 if r.returncode: raise RuntimeError(r.stderr)
 return r.stdout.strip()
assert git('rev-parse','HEAD^')==m['base']
assert git('log','-1','--format=%s')=='[infra][t-80. system-contracts][phase-1][task-1.2] добавить методику и карту контрактов'
assert not git('diff','--cached','--name-only')
for p,d in m['sha256'].items(): assert hashlib.sha256((WT/p).read_bytes()).hexdigest()==d,p
paths=m['commit_groups']['task-2.1']; git('add','--',*paths)
assert set(git('diff','--cached','--name-only').splitlines())==set(paths)
print(git('diff','--cached','--stat')); print(git('commit','-m','[infra][t-80. system-contracts][phase-2][task-2.1] встроить методику во входы процесса'))
git('add','--','CHANGELOG.md'); assert git('diff','--cached','--name-only')=='CHANGELOG.md'
print(git('diff','--cached','--stat')); print(git('commit','-m','[docs][t-80. system-contracts][phase-2][checkpoint] описать раннюю поставку процесса'))
P=git('rev-parse','HEAD')
for p,d in m['sha256'].items(): assert hashlib.sha256(subprocess.check_output(['git','-C',str(WT),'show',P+':'+p])).hexdigest()==d,p
assert set(git('diff','--name-only',m['base'],P).splitlines())==set(m['files']+['CHANGELOG.md'])
assert not git('status','--porcelain')
(OUT/'commits.json').write_text(json.dumps({'base':m['base'],'candidate_P':P,'commits':git('log','--reverse','--format=%H %s',m['base']+'..'+P).splitlines(),'result':'PASS','master_updated':False},ensure_ascii=False,indent=2)+'\n')
print('Committed candidate verified:',P)
