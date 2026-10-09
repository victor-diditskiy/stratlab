from pathlib import Path
import subprocess,tempfile,json,hashlib,zipfile
EV=Path(__file__).resolve().parent; ROOT=EV.parents[4]
manifest=json.loads((EV/'package-manifest.json').read_text()); B=manifest['base']; results=[]
with tempfile.TemporaryDirectory(prefix='t80-package-apply-') as td:
 work=Path(td)
 # Только явные пути процесса: код/конфиги/чувствительные файлы не извлекаются.
 for name in manifest['files']:
  r=subprocess.run(['git','-C',str(ROOT),'show',B+':'+name],capture_output=True)
  if r.returncode==0:
   p=work/name; p.parent.mkdir(parents=True,exist_ok=True); p.write_bytes(r.stdout)
 for args in [['--check'],[]]:
  r=subprocess.run(['git','-C',str(work),'apply',*args,str(EV/'process.patch')],capture_output=True,text=True)
  assert r.returncode==0,r.stderr
 for name,digest in manifest['sha256'].items(): assert hashlib.sha256((work/name).read_bytes()).hexdigest()==digest,name
 results.append('полный process.patch применился на B и совпал с 23 проверенными текстами')
 with zipfile.ZipFile(EV/'before.zip') as z:
  overlaps=[]
  for name in manifest['files']:
   if name not in z.namelist(): continue
   before=z.read(name); assert (ROOT/name).read_bytes()==before,name
   base=subprocess.run(['git','-C',str(ROOT),'show',B+':'+name],capture_output=True)
   if base.returncode!=0:
    assert name=='.agents/skills/upcoming-backlog/SKILL.md' and (work/name).read_bytes().startswith(before.rstrip()),name
    overlaps.append({'path':name,'mode':'сохранён исходный untracked skill как явно указанный вход процесса'})
   elif base.stdout!=before:
    ours=work/name; basefile=work/'base.tmp'; theirs=work/'theirs.tmp'
    basefile.write_bytes(base.stdout); theirs.write_bytes(before)
    merged=subprocess.run(['git','merge-file','-p',str(ours),str(basefile),str(theirs)],capture_output=True)
    assert merged.returncode==0,(name,merged.stdout.decode())
    # Сохраняем заранее подготовленный текст восстановления WIP; не заменяем им опубликованный пакет.
    out=EV/'wip-overlay'/name; out.parent.mkdir(parents=True,exist_ok=True); out.write_bytes(merged.stdout)
    overlaps.append({'path':name,'mode':'трёхстороннее наложение без конфликта; текст сохранён в wip-overlay'})
 results.append('пересекающиеся WIP инструкции сохранены; трёхстороннее восстановление прошло без конфликтов')
(EV/'patch-result.json').write_text(json.dumps({'result':'PASS','base':B,'results':results,'overlaps':overlaps},ensure_ascii=False,indent=2)+'\n')
print('Patch/WIP validation PASS;',len(overlaps),'overlapping process inputs')
