"""Switch only the original lab Master binary; never restore its live database."""
import hashlib,json,pathlib,re,subprocess,sys,time,urllib.request

config=pathlib.Path(sys.argv[1]).resolve()
assert re.fullmatch(r'/opt/hyperrelay/review-tests/RF02/[0-9TZ-]+-[0-9a-f]{6}/master-config.json',str(config))
c=json.loads(config.read_text());assert c['task']=='RF02'
run=config.parent.name
backup=pathlib.Path('/opt/hyperrelay/review-backups/RF02')/run/'master'
candidate=config.parent/'master.next'
def sha(p):return hashlib.sha256(pathlib.Path(p).read_bytes()).hexdigest()
def call(*args):return subprocess.check_output(args,text=True,timeout=50).strip()
mode=sys.argv[2];assert mode in ('candidate','restore')
source=candidate if mode=='candidate' else backup
wanted=c['candidate_sha256'] if mode=='candidate' else c['before_sha256']
assert sha(source)==wanted
assert sha(backup)==c['before_sha256']
if call('systemctl','is-active','hyperrelay-master.service')=='active':
    pid=int(call('systemctl','show','hyperrelay-master.service','-p','MainPID','--value'))
    assert sha('/proc/%d/exe'%pid) in (c['candidate_sha256'],c['before_sha256'])
call('systemctl','stop','hyperrelay-master.service')
call('install','-m','0755',str(source),'/opt/hyperrelay/master/bin/master')
call('systemctl','start','hyperrelay-master.service')
for i in range(60):
    try:
        with urllib.request.urlopen('http://127.0.0.1:18888/api/v1/system/info',timeout=2) as r:assert r.status==200
        break
    except Exception:
        if i==59:raise
        time.sleep(.5)
pid=int(call('systemctl','show','hyperrelay-master.service','-p','MainPID','--value'))
assert sha('/proc/%d/exe'%pid)==wanted
print(json.dumps({'mode':mode,'pid':pid,'sha256':wanted,'database_restored':False}))
