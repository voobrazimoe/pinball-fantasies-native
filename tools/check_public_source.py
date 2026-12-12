#!/usr/bin/env python3
"""Check address-only record layouts and typed native operands without assets."""
import hashlib
import json
from pathlib import Path
import re

root = Path(__file__).resolve().parent.parent
source = (root/'internal/presentation/content.go').read_text()
content = json.loads(re.search(r'const contentJSON = `(.*)`', source, re.S).group(1))
assert set(content) == {'1', '2', '3', '4'}
for table, data in content.items():
    for field in ('scorefont', 'scrollfont', 'animations', 'lampflash'):
        assert field not in data, f'original records embedded: {field}'
    # Explicit small unresolved retail/source exceptions; not matrix prose.
    exceptions = {'FLIPDATAFIL_L','FLIPDATAFIL_R','FLIPDATAFIL_L2','FLIPGFXFIL','FLIPSTRUCFIL','HI_SCORE_FILE'}
    if table == '2': exceptions.add('S_GAMEOVER2')
    assert set(data['texts']) == exceptions
    assert all(len(v) <= 13 for v in data['texts'].values())
    for ref in data['text_refs'].values():
        assert len(ref) == 2 and all(isinstance(v,int) and v >= 0 for v in ref)
    for ref in data['animation_refs'].values():
        assert len(ref) == 4 and ref[0] >= 2 and ref[1] > 0 and ref[2] >= 0 and ref[3] in (0,1)
    assert len(data['lamp_flash_ref']) == 2 and all(v > 0 for v in data['lamp_flash_ref'])
    for command in data['commands'] + data['attract']:
        assert isinstance(command['op'], str)
        for index, value in command.get('nums', {}).items():
            assert 0 <= int(index) < len(command['args'])
            assert isinstance(value, int)
assert not (root/'internal/assets/intro_bios_font.bin').exists()
assert not (root/'analysis/pf8-content.json').exists()
print('PASS: PRG record layouts; typed operands; no embedded matrix prose/animation/flash/font records')

for package,filename in [('partyland','timing_data.go'),('speeddevils','content.go'),('gameshow','content.go'),('stones','content.go')]:
    source=(root/'internal'/package/filename).read_text()
    data=json.loads(re.search(r'const \w+ = `(.*)`',source,re.S).group(1))
    assert all(v == {} for v in data['jingles'].values()), 'embedded jingle records'
    if package in ('partyland','speeddevils'):
        assert all(v == {} for v in data['animations'].values()), 'embedded animation timings'
        assert all(v == 0 for v in data['scrolls'].values()), 'embedded source text lengths'
        assert 'attract' not in data, 'duplicate lamp flash records'
        if package == 'speeddevils':
            assert len(data['lamps']) == 67
            assert all(set(v) == {'offset'} for v in data['lamps'].values()), 'embedded lamp headers'
    else:
        assert all(set(v)=={'ref'} for v in data['lamps'].values()), 'embedded DAC packets'
        assert all('opened' not in g and 'closed' not in g for g in data['gates']), 'embedded gate masks'
        if package == 'stones':
            assert 'areas' not in data, 'embedded area records'
            assert len(data['area_refs']) == 4
            assert sum(v[1] for v in data['area_refs'].values()) == 44
            assert all(len(v) == 2 and v[0] >= 0 and v[1] >= 0 for v in data['area_refs'].values())
print('PASS: native jingle/animation registration and PRG DAC/gate layouts')

profiles=json.loads((root/'internal/datalayout/profiles.json').read_text())
assert set(profiles)=={'INTRO.PRG',*(f'TABLE{n}.PRG' for n in range(1,5))}
for name,profile in profiles.items():
    assert set(profile)=={'profile','regions','pictures'}
    for region in profile['regions']:
        assert set(region) <= {'offset','size','purpose','sha256','kind'}
        assert region['offset']>0 and region['size']>0
        if 'sha256' in region: assert re.fullmatch('[0-9a-f]{64}',region['sha256'])
    for picture in profile['pictures']:
        assert set(picture)=={'offset','kind','width','height','planes'}
print('PASS: runtime compatibility profiles contain addresses, geometry and hashes only')

# B descriptors export only compiled copy addresses and the proved typed cue.
linked=json.loads((root/'internal/datalayout/powerpack.json').read_text())
assert set(linked)=={'INTRO.PRG','TABLE1.PRG','TABLE2.PRG'}
for name,layout in linked.items():
    assert set(layout) == ({'decoded_size','copies','jingles'} if name=='TABLE1.PRG' else {'decoded_size','copies'})
    assert isinstance(layout['decoded_size'],int) and layout['decoded_size']>0
    for copy in layout['copies']:
        assert set(copy)=={'destination','source','size'}
        assert all(isinstance(v,int) and v>0 for v in copy.values())
    for jingle in layout.get('jingles',[]):
        assert jingle=={'role':'S_EMPTY','destination':0x1a9ac,'source':0x1a9bc,'position':62,'repeat':0,'priority':0}
print('PASS: Power Pack descriptors contain reviewed addresses and typed cue semantics only')

# CD descriptors contain only reviewed regions, geometry and semantic tokens.
cd=json.loads((root/'internal/datalayout/deluxe_cd.json').read_text())
assert set(cd)==set(profiles)
for name,layout in cd.items():
    assert set(layout)<= {'decoded_size','copies','source_profile','jingles','selectors'}
    assert isinstance(layout['decoded_size'],int) and layout['decoded_size']>0
    for copy in layout['copies']:
        assert set(copy)=={'destination','source','size'}
        assert all(isinstance(v,int) and v>0 for v in copy.values())
    p=layout['source_profile']
    assert set(p)=={'profile','regions','pictures'} and p['profile']=='dos-deluxe-cd-linked-v1'
    for r in p['regions']:
        assert set(r)<= {'offset','size','purpose','sha256','kind'}
        assert r['offset']>0 and r['size']>0
        assert r['purpose'] in {r['purpose'] for r in profiles[name]['regions']}
        if 'sha256' in r:assert re.fullmatch('[0-9a-f]{64}',r['sha256'])
    for picture in p['pictures']:
        assert set(picture)=={'offset','kind','width','height','planes'}
    for j in layout.get('jingles',[]):
        assert j==dict(role='S_EMPTY',destination=0x1a9ac,source=0xe9e9,position=62,repeat=0,priority=0)
    for s in layout.get('selectors',[]):
        assert set(s)=={'destination','source','raw','native_id','role'}
        assert all(isinstance(s[k],int) and s[k]>0 for k in ('destination','source','raw','native_id'))
        assert re.fullmatch('[A-Z0-9_]+',s['role'])
assert len(cd['TABLE4.PRG']['selectors'])==44
print('PASS: CD descriptors contain address/geometry/hash metadata and typed handler identities only')

alt=json.loads((root/'internal/datalayout/deluxe_cd_alt.json').read_text())
assert set(alt)=={'intro','seeds'}
assert alt['intro']['source_profile']['profile']=='dos-deluxe-cd-alt-linked-v1'
assert set(alt['intro'])=={'decoded_size','copies','source_profile'}
assert len(alt['intro']['source_profile']['pictures'])==17
for span in alt['intro']['copies']:
    assert set(span)=={'destination','source','size'}
    assert all(isinstance(v,int) and v>0 for v in span.values())
for r in alt['intro']['source_profile']['regions']:
    assert set(r)<={'offset','size','purpose','sha256','kind'}
for picture in alt['intro']['source_profile']['pictures']:
    assert set(picture)=={'offset','kind','width','height','planes'}
assert set(alt['seeds'])=={f'TABLE{i}.PRG' for i in range(1,5)}
for seed in alt['seeds'].values():
    assert set(seed)=={'source','destination','initials','sha256'}
    assert seed['source']>0 and seed['destination']>0
    assert len(seed['initials'])==4 and all(re.fullmatch('[A-Z *]{3}',s) for s in seed['initials'])
    assert re.fullmatch('[0-9a-f]{64}',seed['sha256'])
print('PASS: alt CD metadata contains INTRO addresses/geometry and typed factory seed constraints only; no duplicated TABLE map')

# Public builds ship the official 10-minute demo and no other original data.
import subprocess, sys
sys.path.insert(0,str(root/'tools'))
from bundled_demo import DEMO,demo_bytes
demo_bytes()
# The original closing record is embedded by Go, outside the five demo files.
closing = (root/'internal/datalayout/partyland_closing.dat').read_bytes()
assert len(closing) == 307
assert hashlib.sha256(closing).hexdigest() == 'ae0d0cf12d15c2fc2f4e3db5d36c7cacc8d73e5c823fed7798da9e1d1d638f0c'
tracked=subprocess.run(['git','ls-files'],cwd=root,capture_output=True,text=True).stdout.splitlines()
original=[n for n in tracked if Path(n).name!='go.mod' and re.search(r'\.(?:prg|mod|hi|cfg)$',n,re.I) or Path(n).name.upper()=='PINBALL.EXE']
if tracked:
    assert sorted(original)==sorted('internal/demodata/assets/demo/'+n for n in DEMO),original
print('PASS: the bundled 10-minute demo is intact and is the only original data in source')
