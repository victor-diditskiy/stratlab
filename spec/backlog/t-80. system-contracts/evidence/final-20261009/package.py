"""Сохраняет документарный пакет; не применяет его и не меняет Git."""
from pathlib import Path
import hashlib,json,zipfile,subprocess,re
E=Path(__file__).resolve().parent;Q=E.parents[1];R=E.parents[4]
T='c13fd5ea230c6e2404ee330573c98f847769ed2e'
def digest(b):return hashlib.sha256(b).hexdigest()
def base(p):return subprocess.check_output(['git','-C',str(R),'show',T+':'+p])
mp=json.loads((E/'pointer-map.json').read_text())
excluded={'package.zip','overlay-on-T.zip','package-manifest.json','transfer-result.json'}
files=sorted(p for p in Q.rglob('*') if p.is_file() and not (p.parent==E and p.name in excluded))
files+=sorted((R/'spec/contracts').glob('**/*.md'))
files += [R/x['path'] for x in mp]+[R/'.claude/promts/task_flow.md',R/'.claude/promts/short-task-flow.md',R/'spec/upcoming_backlog.md']
assert len(files)==len(set(files))
working={str(p.relative_to(R)):p.read_bytes() for p in files}
overlay=dict(working)
# Разделяем точные вставки задачи и исходные пересекающиеся тела WIP.
for row in mp:
 p=row['path'];s=working[p].decode();block=re.search(r'\n<!-- T80 ownership pointer -->.*?<!-- /T80 ownership pointer -->\n',s,re.S).group()
 old=base(p).decode();pos=old.index('\n');overlay[p]=(old[:pos+1]+block+old[pos+1:]).encode()
# В backlog только отдельная карточка/узел T-80, не общий WIP других задач.
p='spec/upcoming_backlog.md';old=base(p).decode();current=working[p].decode();line=next(l for l in current.splitlines() if l.startswith('|') and '[t-80 ' in l)
card=line.split('|',2)[2]
old+='\n## T-80 — подготовка постоянных контрактов\n\n| Задача | Состояние | Результат |\n|---|---|---|\n|'+card+'\n'
start=old.index('```mermaid');end=old.index('```',start+10)
node=next(l for l in current.splitlines() if 'T80[' in l)
old=old[:end]+node+'\n    class T80 done\n'+old[end:]
overlay[p]=old.encode()
with zipfile.ZipFile(E/'package.zip','w',zipfile.ZIP_DEFLATED) as z:
 for p,b in working.items():z.writestr(p,b)
with zipfile.ZipFile(E/'overlay-on-T.zip','w',zipfile.ZIP_DEFLATED) as z:
 for p,b in overlay.items():z.writestr(p,b)
manifest={'integration_id':'t80-contracts-20261009-01','code_source_sha':T,'working_checkout':str(R),'files':[{'path':p,'working_sha256':digest(b),'overlay_sha256':digest(overlay[p]),'wip_separated':b!=overlay[p]} for p,b in working.items()],'excluded_self_and_result':sorted(excluded),'package_sha256':digest((E/'package.zip').read_bytes()),'overlay_sha256':digest((E/'overlay-on-T.zip').read_bytes()),'publication_preview_sha256':digest((E/'publication-preview.zip').read_bytes()),'note':'package.zip — проверенный основной checkout; overlay — только T-80 поверх T, указатели без исходного WIP. Evidence snapshots архивируют источники, но не накладываются на runtime paths.'}
(E/'package-manifest.json').write_text(json.dumps(manifest,ensure_ascii=False,indent=2)+'\n')
# Проверка на месте по полным текстам, включая untracked evidence.
with zipfile.ZipFile(E/'package.zip') as z:
 for row in manifest['files']:
  p=row['path'];assert z.read(p)==(R/p).read_bytes() and digest(z.read(p))==row['working_sha256']
with zipfile.ZipFile(E/'overlay-on-T.zip') as z:
 for row in manifest['files']:
  p=row['path'];assert digest(z.read(p))==row['overlay_sha256']
  assert p.startswith(('spec/backlog/t-80. system-contracts/','spec/contracts/','.claude/promts/','.claude/skills/','docs/')) or p=='spec/upcoming_backlog.md',p
 for row in mp:
  p=row['path'];clean=re.sub(r'\n<!-- T80 ownership pointer -->.*?<!-- /T80 ownership pointer -->\n','',z.read(p).decode(),flags=re.S)
  assert clean.encode()==base(p),p
assert subprocess.check_output(['git','-C',str(R),'rev-parse','refs/heads/master'],text=True).strip()==T
(E/'transfer-result.json').write_text(json.dumps({'evidence_id':'EV-TRANSFER-002','validation_id':'VAL-STAGE-TRANSFER','result':'PASS','files':len(files),'wip_separated_files':sum(x['wip_separated'] for x in manifest['files']),'method':'Побайтовая сверка сохранённого пакета с основным checkout; overlay bodies с T; REQ-010a, старая копия worktree не накладывалась.','runtime':'NOT_RUN','git_integration':'NOT_PERFORMED'},ensure_ascii=False,indent=2)+'\n')
print('Package / in-place transfer PASS:',len(files),'files; WIP separated:',sum(x['wip_separated'] for x in manifest['files']))
