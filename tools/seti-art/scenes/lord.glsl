//@post {"bloom":0.17,"expo":1.12,"sat":1.1}
#define FAR 30.
#define RELAX .66
#define STEPS 200
#define AIR 24
#define AIRFAR 14.
// a crowned conqueror before an eclipse
const vec3 SUN=vec3(0,1.32,-9.);
float id;
float blade(vec3 p,vec3 a,vec3 b,vec3 c,float w,float th,vec3 face){ // a curved flat blade with a ridge; face: the way its flat side looks
  float d=1e5;vec3 o=a;
  for(int i=1;i<=6;i++){float t=float(i)/6.;vec3 q=mix(mix(a,b,t),mix(b,c,t),t);vec3 pa=p-o,ba=q-o;float k=sat(dot(pa,ba)/dot(ba,ba));vec3 e=pa-ba*k;float h=(float(i)-1.+k)/6.;
    float r=w*pow(1.-h*.99,.75)*(.62+.38*smoothstep(0.,.25,h));vec3 dir=normalize(ba),sd=normalize(cross(dir,face)),up=cross(sd,dir);
    float x=abs(dot(e,sd)),y=abs(dot(e,up)),z=abs(dot(e,dir));d=min(d,max((x*th+y)*(1./sqrt(1.+th*th))-r*th/sqrt(1.+th*th),z-.015));o=q;}
  return d;
}
void take(inout float d,float e,float i){if(e<d){d=e;id=i;}}
float map(vec3 p){
  vec3 q=vec3(abs(p.x),p.yz);float d=1e5,e;id=1.;
  vec3 h=q-vec3(0,1.06,.06);
  // the mask: long, ridged, narrow at the chin
  float hd=sdEll(h-vec3(0,-.02,0),vec3(.300,.50,.36));
  hd=smax(hd,dot(h-vec3(0,-.30,.20),normalize(vec3(.90,-.42,.10)))-.030,.05);
  hd=smax(hd,dot(h,normalize(vec3(.66,.02,1.)))-.268,.02);
  hd=smax(hd,dot(h-vec3(0,.10,.30),normalize(vec3(.12,.62,1.)))-.006,.02);
  float brow=dot(h-vec3(.02,.040,.0),normalize(vec3(-.42,1.,0.)));hd-=.020*smoothstep(.030,.0,abs(brow-.030))*step(0.,h.z);           // brow edge
  float gro=abs(fract((h.x-.02*h.y)*24.)-.5);hd+=.010*smoothstep(.20,.08,gro)*smoothstep(-.06,-.12,h.y)*smoothstep(.16,.13,h.x)*step(.05,h.z);
  hd=max(hd,-(max(abs(h.x-.170-.10*(h.y+.1))-.004,max(h.y+.02,.0-h.z))));                                                                // seam of the cheek
  take(d,hd,1.);
  take(d,max(sdBox(h-vec3(0,.12,.27),vec3(.016,.32,.11)),-.20-h.y)-.004,1.);
  // the crown: a sun of blades
  for(int i=0;i<5;i++){float f=float(i),a=f*.335;float L=(i==0?1.10:i==1?.84:i==2?.98:i==3?.70:.80);vec3 dir=normalize(vec3(sin(a),cos(a),-.10-.03*f));vec3 r0=vec3(sin(a)*.235,.27+cos(a)*.16,.03-.03*f);
    take(d,blade(h,r0-dir*.08,r0+dir*L*.55+vec3(.02*f,-.012*f,0),r0+dir*L+vec3(-.02*f,.055*f,-.05),.066-.004*f,.36,vec3(0,0,1)),1.);}
  take(d,max(abs(sdEll(h-vec3(0,.24,-.02),vec3(.31,.15,.34)))-.018,abs(h.y-.24+.10*h.z*1.4)-.045),1.);
  // a high collar
  for(int i=0;i<3;i++){float f=float(i);vec3 a=vec3(.13+f*.10,.50-f*.05,.18-f*.12);take(d,blade(q,a-vec3(0,.14,0),a+vec3(.12+.03*f,.14,-.03),a+vec3(.20+.09*f,.40+.03*f,-.13),.120,.18,normalize(vec3(.35,.1,1))),1.);}
  // breast: plates folded towards the middle
  vec3 c=q-vec3(0,-.40,-.12);float ch=sdEll(c,vec3(.98,1.02,.50));ch=smax(ch,dot(c,normalize(vec3(.46,.16,1.)))-.44,.03);
  float st=c.y+c.x*.82;float pl=fract(st*2.7);ch-=.040*(1.-pl)*smoothstep(.0,.06,pl);take(d,ch,1.);
  // shoulders: blades like the pinions of a wing
  for(int i=0;i<4;i++){float f=float(i);vec3 g=q-vec3(.86+.085*f,.20-.115*f,-.08);g.xy=rot(.50+.16*f)*g.xy;float sh=max(abs(sdEll(g,vec3(.40,.24,.36)))-.016,-g.y+.015);sh=max(sh,.006-abs(length(g.xz*vec2(.9,1.))-.33));take(d,sh*.8,1.);}
  take(d,sdEll(q-vec3(.88,.06,-.10),vec3(.36,.24,.30)),1.);
  for(int i=0;i<6;i++){float f=float(i),a=mix(1.12,-.42,f/5.);vec3 dir=vec3(cos(a),sin(a),-.12);float L=(i==0?.92:i==1?1.12:i==2?1.16:i==3?1.02:i==4?.86:.70);vec3 r0=vec3(.58+.085*f,.42-.085*f,.17-.035*f);
    take(d,blade(q,r0-dir*.12,r0+dir*L*.55+vec3(.02,-.10+.01*f,.03),r0+dir*L+vec3(-.05,.10,-.08),.155-.008*f,.20,normalize(vec3(.12,.30,1.))),1.);}
  // cloak
  vec3 k=q-vec3(0,-1.92,-.45);float an=atan(k.x,k.z+.5);float fold=.070*sin(k.x*7.+1.5*sin(k.y*1.3+k.x))+.028*sin(k.x*19.+k.y*2.);float cl=sdEll(k,vec3(2.75,2.22,.86))+fold*smoothstep(2.2,.9,k.y);take(d,cl*.55,2.);
  // the sign on its breast: a black sun
  vec3 m=q-vec3(0,.06,.375);m.yz=rot(.10)*m.yz;take(d,sdTorus(m.xzy,vec2(.105,.013)),3.);take(d,sdCyl(m.xzy,.088,.018),1.);
  return d;
}
Mat mat(vec3 p,vec3 n){
  map(p);float i=id;vec3 h=vec3(abs(p.x),p.yz)-vec3(0,1.06,.06);
  if(i==3.)return Mat(vec3(0),.3,0.,vec3(1.,.36,.07)*9.);
  if(i==2.)return Mat(vec3(.030,.014,.018),.75,0.,vec3(0));
  float t=(h.x-.040)/.178;float yc=-.020+.098*t+.020*t*t,th=.0175*sqrt(sat(sin(PI*pow(sat(t),.75))))+.002;
  vec3 e=vec3(0);if(t>0.&&t<1.&&h.z>.08&&abs(h.y-yc)<th)e=vec3(1.,.52,.12)*34.;
  float w=fbm(p*5.,4),f=fbm(p*vec3(30.,9.,30.),3);
  // old gold laid along the edges
  return Mat(mix(vec3(.105,.090,.100),vec3(.30,.17,.10),sat(w*1.3+.1)),.27+.16*sat(w+.3)+.08*f,1.,e);
}
vec3 corona(vec2 q){ // q: units of the dark disc
  float l=length(q),a=atan(q.y,q.x);vec3 dir=vec3(cos(a),sin(a),0);
  float n=.5+.5*fbm(dir*1.9+vec3(3.,0,l*.22),5),f=.5+.5*fbm(dir*8.+vec3(0,0,l*.45),5),g=pow(sat(.5+.6*noise(dir*15.+vec3(0,0,l*.2))),2.);
  float x=max(l-1.,0.),st=pow(n,2.4)*2.6;
  vec3 c=vec3(1.,.70,.38)*exp(-x*15.)*4.5+vec3(1.,.33,.075)*exp(-x*(3.6-2.5*sat(st)))*(.22+1.25*st*f+.35*g*st)+vec3(.50,.045,.03)*exp(-x*.95)*(.22+.55*n);
  c*=smoothstep(.985,1.010,l);
  c+=vec3(1.,.88,.72)*exp(-pow((l-1.005)/.010,2.))*8.;
  // a last bead of the sun
  float b=length(q-vec2(cos(.92),sin(.92))*1.003);c+=vec3(1.,.90,.75)*(.0030/(b*b+.0005))+vec3(1.,.6,.3)*.012/(b*b+.03);
  return c;
}
vec3 sky(vec3 rd,bool seen){
  vec3 s=normalize(SUN),r=normalize(cross(s,vec3(0,1,0))),u=cross(r,s);
  if(dot(rd,s)<=0.)return vec3(.010,.010,.018)+vec3(.05,.07,.14)*smoothstep(.2,1.,rd.y)+vec3(.03,.045,.10)*smoothstep(.3,1.,rd.z);
  vec2 q=vec2(dot(rd,r),dot(rd,u))/dot(rd,s)*4.0;
  vec3 c=corona(q);if(seen)c+=(stars(rd,.9)+nebula(rd,vec3(.34,.03,.02),vec3(.16,.03,.07),8.2)*.45)*smoothstep(1.,1.5,length(q));
  return c;
}
vec3 lights(vec3 p,vec3 n,vec3 v,Mat m){
  if(id==3.)return vec3(0);
  float a=rnd()*TAU;vec3 at=SUN+vec3(cos(a),sin(a),0)*3.0;
  return sun(p,n,v,m,at-p,.08,vec3(1.,.42,.14)*20.)+sun(p,n,v,m,vec3(-.8,.75,.65),.25,vec3(.30,.42,.80)*1.15)+sun(p,n,v,m,vec3(.95,.15,.45),.25,vec3(.85,.22,.08)*.65)+lamp(p,n,v,m,vec3(0,.06,.75),.05,vec3(1.,.36,.07)*.10);
}
vec4 gas(vec3 p,vec3 rd){
  float y=smoothstep(.55,-1.5,p.y-.18*abs(p.x)),b=smoothstep(3.4,.3,abs(p.z+.4));
  if(y*b<.01)return vec4(0);
  vec3 q=p*vec3(1.2,.9,1.2)+vec3(0,-.5,0);float n=fbm(q+.6*fbm(q*1.7,3),5);float d=max(0.,n*1.5+.10)*y*b*2.0;
  float back=pow(sat(dot(rd,normalize(SUN-p))),7.);
  return vec4(vec3(1.,.27,.075)*d*(.03+.75*back)+vec3(.035,.05,.10)*d*.16,d);
}
#include core
vec3 shade(vec2 uv){
  vec3 ro=vec3(0,-.10,5.2),ta=vec3(0,.70,0);vec3 rd=look(uv,ro,ta,1.50);
  vec3 c=trace(ro,rd,2);
  // its fleet, tiny against the light
  float t;if(!march(ro,rd,FAR,t))for(int s=0;s<2;s++)for(int i=0;i<9;i++){float f=float(i),k=(mod(f,2.)*2.-1.)*ceil(f*.5);float sg=s==0?-1.:1.;
    vec2 q=uv-(vec2(sg*.555,s==0?.150:.235)+vec2(k*.026,-abs(k)*.0135*1.));float z=.0072*(1.-.05*abs(k));
    float d=max(abs(q.x)*2.2+q.y*.9-z,-q.y-z*.55);if(d<0.)c=vec3(.012,.006,.008);c+=vec3(1.,.55,.2)*.0000016/(dot(q+vec2(0,z*.55),q+vec2(0,z*.55))+.0000022);}
  return c;
}
