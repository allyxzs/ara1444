#!/usr/bin/env python3
"""Generate assets/print.png and assets/demo.gif (PIL, deterministic)."""
import math, os
from PIL import Image, ImageDraw, ImageFont
ROOT=os.path.join(os.path.dirname(os.path.abspath(__file__)),"..")
ACC="#6ee7b7"
def font(s,bold=False):
    p="/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    return ImageFont.truetype(p,s) if os.path.exists(p) else ImageFont.load_default()
def frame(t):
    im=Image.new("RGB",(1200,675),(7,11,20)); d=ImageDraw.Draw(im,"RGBA")
    for i in range(90):
        x=(i*137)%1200; y=(i*89)%675; d.ellipse([x,y,x+3,y+3],fill=(180,200,255,140))
    d.rounded_rectangle([60,50,1140,625],28,fill=(16,24,44,235),outline=(42,55,87),width=2)
    d.rounded_rectangle([95,85,300,122],18,outline=ACC,width=2)
    d.text((115,93),"ARA 1444",font=font(22,True),fill=ACC)
    for i,l in enumerate(["EN","PT","ES"]):
        x=930+i*62; d.rounded_rectangle([x,85,x+52,122],18,fill=ACC if i==0 else (27,39,69))
        d.text((x+11,93),l,font=font(20,True),fill=(8,17,31) if i==0 else (219,228,255))
    d.text((95,145),"Exomoon Hunter",font=font(52,True),fill=(238,242,255))
    d.text((95,210),"The transits arrive early, then late — something is tugging the planet.",font=font(25),fill=(170,182,211))
    kind="bars"
    if kind=="spectrum":
        for x in range(95,1105):
            h=(x-95)/1010; d.line([x,330,x,410],fill=(int(80+175*h),int(120-70*h),int(255-200*h)),width=1)
        mx=95+int((0.15+0.7*t)*1010); d.line([mx,310,mx,430],fill=(255,255,255),width=5)
        d.text((95,450),"z = %.2f"%(0.1+1.6*t),font=font(44,True),fill=ACC)
    elif kind=="curve":
        pts=[];pts2=[]
        for i in range(101):
            x=120+i*9.6;r=i/100;v=1-math.exp(-3*r);pts.append((x,520-190*v))
            pts2.append((x,520-190*v*math.exp(-1.1*max(0,r-0.35))))
        d.line([(120,520),(1080,520)],fill=(90,105,140),width=2)
        d.line(pts,fill=ACC,width=6);d.line(pts2,fill=(251,191,36),width=4)
        d.text((95,545),"v flat vs v baryons",font=font(30,True),fill=ACC)
    elif kind=="bars":
        base=470
        for i in range(18):
            x=130+i*52;h=int(120*math.sin(i*1.15+t*6.28))
            d.rectangle([x,min(base,base-h),x+30,max(base,base-h)],fill=ACC if h>=0 else (56,189,248))
        d.line([(110,base),(1100,base)],fill=(200,210,240),width=3)
        d.text((95,545),"O-C residuals (min)",font=font(30,True),fill=ACC)
    else:
        cx,cy=600,430
        for r,col in [(190,(56,189,248)),(150,ACC),(95,(251,191,36))]:
            d.ellipse([cx-r,cy-r*0.42,cx+r,cy+r*0.42],outline=col,width=8)
        d.ellipse([cx-22,cy-22,cx+22,cy+22],fill=(253,224,71))
        ang=t*6.28;px=cx+150*math.cos(ang);py=cy+63*math.sin(ang)
        d.ellipse([px-14,py-14,px+14,py+14],fill=(255,255,255))
        d.text((95,545),"Goldilocks ring",font=font(30,True),fill=ACC)
    return im
os.makedirs(os.path.join(ROOT,"assets"),exist_ok=True)
frame(0.45).save(os.path.join(ROOT,"assets","print.png"))
frames=[frame(i/23) for i in range(24)]
frames[0].save(os.path.join(ROOT,"assets","demo.gif"),save_all=True,append_images=frames[1:],duration=90,loop=0)
print("assets ok")
