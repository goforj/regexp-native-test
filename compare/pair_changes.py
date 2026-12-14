"""Test whether rare interior bytes in one window become frequent elsewhere."""
cases=[]
for i,lit in enumerate([b'bluegreen',b'abcdefghijklmnopqrstuvwxy']):
    header=(lit[:1]+b'?!'+lit[3:])*320
    for j,gap in enumerate([0,1,9,32,55,63,64,79,127,255,511,1023]):
        spacer=(b'0123456789'*103)[:gap]
        for k,mode in enumerate(['plain','late','center','scatter']):
            unit=b'012345'+lit[1:]+spacer
            body=bytearray((unit*(1+131072//len(unit)))[:131072])
            if mode=='center':
                at=(len(body)-len(header))//2
                body[at:at+48]=b'bxxxxxxx'*6
            if mode=='scatter':
                body[::512]=lit[:1]*len(body[::512])
            text=header+bytes(body)
            if mode=='late':text+=lit
            cases.append((f'pairs-{i}-{j}-{mode}',lit.decode(),text))
assert len(cases)==len({(e,b) for k,e,b in cases})==96
