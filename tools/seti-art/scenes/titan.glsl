//@post {"bloom":0.17,"expo":1.15,"sat":1.1}
#define FAR 26.
#define RELAX .78
#define STEPS 200
#define AIR 22
#define AIRFAR 14.
// a machine as big as a temple, with a vault in its chest
float id;
void take(inout float d,float e,float i){if(e<d){d=e;id=i;}}
float rbox(vec3 p,vec3 b,float r){return sdBox(p,b-r)-r;}
float cylZ(vec3 p,float r,float h){return sdCyl(p.xzy,r,h);}
float link_(vec3 p,float le,float r1,float r2){vec3 q=vec3(p.x,max(abs(p.y)-le,0.),p.z);return length(vec2(length(q.xy)-r1,q.z))-r2;}
float chain(vec3 p,vec3 a,vec3 b,float z){
  vec3 d=normalize(b-a),s=normalize(cross(d,vec3(0,0,1))),u=cross(s,d);vec3 q=p-a;q=vec3(dot(q,s),dot(q,d),dot(q,u))/z;float L=length(b-a)/z;
  if(length(q.xz)>.3)return (length(q.xz)-.2)*z;
  const float c=.20;float k=floor(q.y/c+.5);float r=1e5;
  for(int j=-1;j<=1;j++){float m=k+float(j);if(m<0.||m*c>L)continue;vec3 w=q;w.y-=m*c;if(mod(m,2.)>.5)w.xz=w.zx;r=min(r,link_(w,.085,.068,.028));}
  return r*z;
}
float key(vec2 u,float c){ // lines like the meanders of a lost people
  vec2 i=floor(u/c),f=fract(u/c)-.5;float h=h31(vec3(i,5.));if(h<.5)f.x=-f.x;if(fract(h*7.)<.5)f=f.yx;
  float d=min(abs(length(f-.5)-.5),abs(length(f+.5)-.5));d=min(d,max(abs(max(abs(f.x),abs(f.y))-.16),0.));return d*c;
}
float map(vec3 p){
  vec3 q=vec3(abs(p.x),p.yz);float d=1e5;id=1.;
  // chest: slabs laid over each other
  vec3 c=q-vec3(0,-.62,0);
  take(d,rbox(c-vec3(0,.10,-.12),vec3(.86,.72,.40),.08),1.);
  take(d,rbox(c-vec3(0,-1.3,-.16),vec3(.62,.90,.32),.08),4.);for(int i=0;i<5;i++)take(d,rbox(c-vec3(0,-.80-.17*float(i),-.10),vec3(.70-.02*float(i),.050,.36),.02),i%2==0?2.:1.);
  for(int i=0;i<3;i++){float f=float(i);vec3 t=q-vec3(.60-.03*f,.30-.075*f,-.10+.05*f);t.xy=rot(.42)*t.xy;take(d,rbox(t,vec3(.40+.04*f,.040,.36),.014),i%2==0?4.:2.);}
  vec3 g=c-vec3(.50,.42,.24);g.xy=rot(-.16)*g.xy;g.xz=rot(-.22)*g.xz;float pe=rbox(g,vec3(.46,.27,.16),.045);{float k=max(abs(g.x)*.62,abs(g.y));pe=max(pe,.0055-abs(mod(k+.0225,.045)-.0225)+max(0.,.140-g.z)+max(0.,.045-k)+max(0.,k-.215));}take(d,pe,1.);
  g=c-vec3(.60,-.12,.20);g.xz=rot(-.30)*g.xz;take(d,rbox(g,vec3(.26,.22,.15),.04),4.);
  g=c-vec3(.56,-.56,.16);g.xz=rot(-.34)*g.xz;take(d,rbox(g,vec3(.24,.17,.14),.04),1.);
  for(int i=0;i<3;i++)take(d,rbox(c-vec3(.60,-.12+.09-.09*float(i),.345-.02*float(i)),vec3(.15,.014,.03),.008),2.);
  // vault door in a deep ring
  vec3 v=p-vec3(0,-.66,.36);float r=length(v.xy),a=atan(v.y,v.x);
  float rim=cylZ(v,.560,.13)-.012;rim=max(rim,-cylZ(v-vec3(0,0,.05),.445,.2));rim=max(rim,.009-abs(r-.525)+max(0.,.13-v.z));take(d,rim,2.);
  float ba=(fract(a/TAU*20.)-.5)*TAU*.485/20.;take(d,length(vec3(ba,r-.485,v.z-.142))-.020,3.);
  float teeth=.016*smoothstep(-.15,.15,sin(a*22.));
  float disc=cylZ(v,.405+teeth,.085)-.006;disc=max(disc,.010-abs(r-.325)+max(0.,.075-v.z));disc=max(disc,.008-abs(r-.185)+max(0.,.075-v.z));
  float tk=abs(fract(a/TAU*60.)-.5)/60.*TAU*r;tk=.5/60.*TAU*r-tk;float big=step(.79,fract(floor(a/TAU*60.+.5)/5.+.01));disc=max(disc,.0042-tk+max(0.,.075-v.z)+max(0.,abs(r-(.272-.010*big))-(.026+.012*big)));take(d,disc,4.);
  for(int i=0;i<8;i++){float t=float(i)/8.*TAU+.39;vec2 e=vec2(cos(t),sin(t));float al=dot(v.xy,e),ac=dot(v.xy,vec2(-e.y,e.x));take(d,rbox(vec3(al-.155,ac,v.z-.115),vec3(.155,.014,.018),.006),2.);take(d,length(vec3(al-.325,ac,v.z-.112))-.026,2.);}
  take(d,cylZ(v-vec3(0,0,.12),.072,.04)-.010,2.);take(d,length(v-vec3(0,0,.13))-.056,5.);
  // three seals hold it shut
  for(int i=0;i<3;i++){float t=float(i)*TAU/3.+PI*.5;vec2 e=vec2(cos(t),sin(t));vec3 o=v-vec3(e*.535,.10);float al=dot(v.xy,e),ac=dot(v.xy,vec2(-e.y,e.x));
    take(d,rbox(vec3(al-.50,ac,v.z-.13),vec3(.115,.088,.05),.016),2.);take(d,rbox(vec3(al-.385,ac,v.z-.13),vec3(.045,.050,.032),.010),4.);take(d,length(o-vec3(0,0,.085))-.056,6.+float(i));}
  // neck
  for(int i=0;i<4;i++){float f=float(i);take(d,rbox(q-vec3(0,.23+f*.070,-.06),vec3(.50-.075*f,.026,.34-.045*f),.010),i%2==0?2.:4.);}
  // the head: a small temple with one long slit
  vec3 h=q-vec3(0,.64,.02);
  float he=rbox(h,vec3(.235,.225,.24),.035);he=smax(he,dot(h,normalize(vec3(.62,-.0,1.)))-.262,.012);he=smax(he,dot(h-vec3(0,-.12,.2),normalize(vec3(.5,-.75,.35)))-.045,.012);
  float vis=max(abs(h.y-.030)-.021,.16-h.z);he=max(he,-vis);float gr=max(abs(mod(h.x+.0175,.035)-.0175)-.007,abs(h.y+.125)-.060);he=max(he,-max(gr,max(.20-h.z,h.x-.110)));take(d,he,1.);
  take(d,max(rbox(h-vec3(0,.03,0),vec3(.205,.045,.215),.02),dot(h,normalize(vec3(.62,-.0,1.)))-.235),9.);
  for(int i=0;i<4;i++){float f=float(i);take(d,max(rbox(h-vec3(0,.225+f*.060,.0-.012*f),vec3(.270-.052*f,.032,.270-.045*f),.008),dot(h,normalize(vec3(.62,-.0,1.)))-.300+.050*f),i%2==0?2.:4.);}
  take(d,length((h-vec3(0,.340,.170))*vec3(1.,1.,1.4))-.030,5.);
  take(d,rbox(h-vec3(.268,-.03,.0),vec3(.035,.20,.10),.012),2.);take(d,sdCyl((h-vec3(.31,.02,.02)).yxz,.075,.02)-.010,4.);
  // shoulders like the towers of a gate
  vec3 s=q-vec3(1.30,.14,-.08);s.xy=rot(.10)*s.xy;
  float sb=rbox(s,vec3(.44,.40,.46),.10);sb=max(sb,.010-abs(s.y+.10)+max(0.,.0));take(d,sb,1.);
  for(int i=0;i<3;i++){float f=float(i);take(d,rbox(s-vec3(.02,.36+f*.085,0),vec3(.50-.10*f,.050,.52-.09*f),.018),i%2==0?2.:4.);}
  vec3 sd=s-vec3(0,-.02,.46);float sr=length(sd.xy);float sc=cylZ(sd,.27,.035)-.010;sc=max(sc,.010-abs(sr-.205)+max(0.,.03-sd.z));take(d,sc,2.);take(d,cylZ(sd,.165,.055)-.008,4.);
  float sa=atan(sd.y,sd.x);take(d,length(vec3((fract(sa/TAU*12.)-.5)*TAU*.24/12.,sr-.24,sd.z-.045))-.015,3.);take(d,cylZ(sd,.060,.075)-.008,2.);
  // arms
  vec3 m=q-vec3(1.40,-.86,-.06);take(d,rbox(m-vec3(0,-.9,0),vec3(.30,1.5,.32),.07),4.);for(int i=0;i<8;i++)take(d,rbox(m-vec3(0,.36-.26*float(i),0),vec3(.345,.045,.365),.015),2.);
  // chains hold it
  take(d,chain(q,vec3(1.42,.62,.25),vec3(2.9,2.05,1.15),1.25),10.);
  take(d,chain(q,vec3(.98,-.62,.52),vec3(2.5,-.05,1.9),1.0),10.);
  // a bridge leads to it; travellers with lamps
  if(p.y<-1.05){float idb=id;vec3 b=(p-vec3(0,-1.36,2.35))/.52;float d0=d;d=1e5;take(d,rbox(b,vec3(.150,.022,3.),.006),11.);take(d,sdBox(vec3(abs(b.x)-.142,b.y-.034,b.z),vec3(.004,.004,3.)),11.);
    float z=clamp(floor(b.z/.30+.5),-9.,9.)*.30;take(d,sdBox(vec3(abs(b.x)-.142,b.y-.050,b.z-z),vec3(.0035,.036,.0035)),11.);take(d,length(vec3(abs(b.x)-.142,b.y-.094,b.z-z))-.0095,12.);
    for(int i=0;i<2;i++){vec3 t=b-vec3(-.030+.052*float(i),.022,1.30+.07*float(i));take(d,sdTaper(t,vec3(0,.004,0),vec3(0,.052,0),.0135,.0075),11.);take(d,length(t-vec3(0,.066,0))-.0078,11.);}
    take(d,max(rbox(vec3(b.x,b.y+.12,mod(b.z+.31,.62)-.31),vec3(.05,.10,.045),.01),abs(b.z)-2.9),11.);d*=.52;if(d0<d){d=d0;id=idb;}}
  return d;
}
Mat mat(vec3 p,vec3 n){
  map(p);float i=id;float w=fbm(p*2.7,5),f=fbm(p*12.,4);
  if(i==5.)return Mat(vec3(0),.3,0.,vec3(1.,.62,.24)*7.);
  if(i==6.)return Mat(vec3(0),.3,0.,vec3(1.,.09,.36)*11.);if(i==7.)return Mat(vec3(0),.3,0.,vec3(1.,.50,.05)*10.);if(i==8.)return Mat(vec3(0),.3,0.,vec3(.07,.36,1.)*12.);
  if(i==9.)return Mat(vec3(0),.3,0.,vec3(1.,.56,.16)*(16.*smoothstep(.24,.0,abs(p.x))+3.));
  if(i==11.)return Mat(vec3(.06,.06,.07),.7,0.,vec3(0));if(i==12.)return Mat(vec3(0),.5,0.,vec3(1.,.62,.25)*22.);
  vec3 bronze=mix(vec3(.56,.31,.14),vec3(.27,.14,.07),sat(w*1.2+.5)),pat=vec3(.075,.24,.205);
  float ve=smoothstep(.02,.40,w+.5*f-.25*n.y+.06);if(i==2.||i==3.){bronze=mix(vec3(.80,.50,.21),vec3(.45,.24,.10),sat(f+.35));ve*=.45;}
  if(i==10.){bronze=vec3(.13,.125,.13);ve=0.;}
  return Mat(mix(bronze,pat,ve*.85)*(1.+.3*f),.29+.30*ve+.18*sat(f+.3),1.-.85*ve,vec3(0));
}
vec3 sky(vec3 rd,bool seen){
  vec3 c=nebula(rd,vec3(.015,.22,.24),vec3(.05,.09,.27),5.7)*.6;
  if(!seen){c+=vec3(.9,1.,.95)*1.7*smoothstep(.74,.96,dot(rd,normalize(vec3(-.55,.8,.35))))+vec3(1.,.6,.3)*1.1*smoothstep(.7,.95,dot(rd,normalize(vec3(.9,-.1,.5))));return c+vec3(.010,.022,.028);}
  c+=stars(rd,.9);
  vec2 q=(rd.xy/-rd.z-vec2(0.,.395))*3.35;float l=length(q),a=atan(q.y,q.x);if(rd.z<0.){
    float ring=exp(-pow((l-1.02)/.009,2.))+exp(-pow((l-1.30)/.008,2.))+.6*exp(-pow((l-.93)/.005,2.));
    float k=floor(a/TAU*36.),s=(fract(a/TAU*36.)-.5)*TAU*1.16/36.;vec3 h=h33(vec3(k,2.,7.));vec2 g=vec2(s,l-1.16);
    float ru=min(min(abs(g.x+(h.x-.5)*.08)+step(.075,abs(g.y)),abs(g.y-(h.y-.5)*.1)+step(.045,abs(g.x))),abs(length(g-vec2(0,(h.z-.5)*.06))-.028));
    ring+=exp(-pow(ru/.0065,2.))*.9;
    c+=vec3(1.,.60,.22)*ring*2.3*(.35+.65*sat(.6+noise(vec3(q*1.6,3.))))+vec3(.9,.60,.30)*.16*exp(-abs(l-1.1)*2.4)+vec3(.25,.75,.75)*.12*exp(-l*1.1);}
  return c;
}
vec3 lights(vec3 p,vec3 n,vec3 v,Mat m){
  if((id>=5.&&id<=9.)||id==12.)return vec3(0);float i=id;
  vec3 c=sun(p,n,v,m,vec3(-.60,.90,.42),.05,vec3(.85,1.,.98)*6.0)+sun(p,n,v,m,vec3(.80,.40,-.45),.1,vec3(1.,.58,.28)*10.)+sun(p,n,v,m,vec3(-.8,.25,-.55),.1,vec3(.2,.75,.85)*7.);
  c+=lamp(p,n,v,m,vec3(0,-.125,.74),.05,vec3(1.,.09,.36)*.26)+lamp(p,n,v,m,vec3(-.463,-.928,.74),.05,vec3(1.,.50,.05)*.26)+lamp(p,n,v,m,vec3(.463,-.928,.74),.05,vec3(.07,.36,1.)*.34)+lamp(p,n,v,m,vec3(0,.67,.50),.05,vec3(1.,.56,.16)*.10);
  if(i==11.){float z=clamp(floor((p.z-2.35)/.156+.5),-9.,9.)*.156+2.35;c+=lamp(p,n,v,m,vec3(p.x<0.?-.074:.074,-1.311,z),.007,vec3(1.,.62,.25)*.0075);}
  return c;
}
vec4 gas(vec3 p,vec3 rd){
  vec3 q=p*.95+vec3(0,.3,0);float n=.5+.5*fbm(q+.5*fbm(q*2.,3),5);float d=.032*n+1.5*n*n*smoothstep(-.90,-1.8,p.y);
  vec3 l=normalize(vec3(-.60,.90,.42));float s=rnd()<.34?shadow(p,l,6.)*3.:0.;
  return vec4(vec3(.25,.60,.62)*d*.36*s+vec3(.02,.09,.115)*d,d);
}
#include core
vec3 shade(vec2 uv){
  vec3 ro=vec3(0,-1.235,4.30),ta=vec3(0,-.205,0);vec3 rd=look(uv,ro,ta,1.56);
  return trace(ro,rd,2);
}
