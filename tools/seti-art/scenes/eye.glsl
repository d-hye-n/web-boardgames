//@post {"bloom":0.105,"expo":1.1,"sat":1.12}
#define FAR 30.
#define AIR 1
// a tear in space, and what looks back through it
const vec2 E0=vec2(0.,.035);
float slot(vec2 p){ // below nought inside the tear
  p-=E0;float x=p.x/.66,w=.255*pow(max(0.,1.-x*x),.82);
  float n=.018*noise(vec3(p*9.,1.))+.010*noise(vec3(p*24.,2.));
  float up=p.y-w*1.02-.02*x,lo=-p.y-w*.86-.012*x;
  float d=max(up,lo)+n*(1.-.3*abs(x));return max(d,(abs(x)-1.)*.4)*.8;
}
vec3 iris(vec2 p){
  p-=E0;float a=atan(p.y,p.x),l=length(p);vec3 c=vec3(0);
  // the pupil: a tall slit of nothing with a ring of bent light
  float pu=length(p*vec2(3.1,1.)+vec2(.004*noise(vec3(p*20.,4.)),0.))-.118;
  float R=.205;
  for(int k=0;k<5;k++){ // fibres at several depths
    float f=float(k),dep=1.+f*.09;vec2 q=p*dep;float lr=length(q);float ang=atan(q.y,q.x)+f*1.7+.35*noise(vec3(q*7.,f))+lr*1.2;
    vec3 u=vec3(cos(ang),sin(ang),0.)*(8.+f*5.)+vec3(0,0,lr*5.+f*9.);
    float fb=pow(sat(1.-abs(noise(u))*1.7),4.)+.55*pow(sat(1.-abs(noise(u*2.3+4.))*1.7),5.);
    float env=smoothstep(R*1.12,R*.72,lr)*smoothstep(-.02,.05,pu);
    vec3 col=mix(vec3(1.,.78,.38),vec3(1.,.16,.5),smoothstep(.05,.13,lr));col=mix(col,vec3(.36,.12,1.),smoothstep(.12,.2,lr));
    c+=col*fb*env*(.95-.13*f);
  }
  c+=vec3(1.,.32,.55)*.16*smoothstep(R*1.1,.06,l);
  c*=1.-.75*smoothstep(R*.8,R*1.02,l)*smoothstep(R*1.3,R*1.02,l); // dark rim
  // light bent round the pupil
  c+=vec3(1.,.83,.55)*(exp(-pow(pu/.007,2.))*3.6+exp(-max(pu,0.)/.02)*1.1);
  // the white of the eye is a storm
  float o=smoothstep(R*.94,R*1.25,l);vec2 w=p;w=rot(1.6*exp(-l*3.2))*w;
  float st=ridge(vec3(w*vec2(3.6,6.5),1.5)+.8*fbm(vec3(w*5.,3.),4),6);
  c+=o*(vec3(.42,.08,.75)*pow(st,3.2)*1.5+vec3(1.,.2,.45)*pow(st,9.)*1.8+vec3(.06,.02,.16));
  c*=smoothstep(-.006,.012,pu); // nothing comes out of it
  return c*1.25;
}
vec3 out_(vec2 uv,vec3 rd,float d){
  // broken panes of space round the tear
  vec2 g=uv*7.5;vec2 i=floor(g),f=fract(g);float b1=9.,b2=9.;vec2 id=vec2(0);
  for(int y=-1;y<=1;y++)for(int x=-1;x<=1;x++){vec2 o=vec2(x,y);vec2 r=h33(vec3(i+o,5.)).xy*.85+.075;float e=length(o+r-f);if(e<b1){b2=b1;b1=e;id=i+o;}else if(e<b2)b2=e;}
  float near=smoothstep(.17,.0,d),gap=b2-b1;vec3 h=h33(vec3(id,8.));
  vec3 rr=normalize(rd+(h-.5)*.5*near);
  vec3 c=(stars(rr,1.)*1.2+nebula(rr,vec3(.10,.06,.30),vec3(.05,.10,.30),6.1)*.7)*(1.-.35*near*h.y);
  c+=vec3(.16,.05,.30)*near*near*h.z*.9;
  float cr=exp(-gap*gap*2600.)*1.2+exp(-gap*18.)*.13;
  c+=vec3(1.,.42,.95)*cr*near*near*1.7;
  // long cracks run out from the corners
  return c;
}
float crack(vec2 p,float s){p.y+=.05*noise(vec3(p.x*5.,s,1.))+.022*noise(vec3(p.x*17.,s,2.));return abs(p.y);}
float map(vec3 p){ // splinters of rock drawn in towards it
  float d=1e5;
  for(int i=0;i<13;i++){float f=float(i);vec3 h=h33(vec3(f,3.,9.));float a=f*2.39+.4,R=mix(1.35,2.35,h.x);
    vec3 at=vec3(cos(a)*R*1.42,sin(a)*R*.86,mix(-.4,1.5,h.y));vec3 q=p-at;float s=mix(.05,.21,pow(h.z,2.2));
    float bd=length(q)-s*2.2;if(bd>.25){d=min(d,bd);continue;}
    q.xy=rot(f*1.3)*q.xy;q.yz=rot(f*2.1)*q.yz;
    float e=sdBox(q,vec3(1.,.62,.45)*s)-s*.12;e=max(e,dot(q,normalize(h-.5))-s*.45);e+=s*.22*fbm(q/s*1.4+f,4);d=min(d,e*.7);}
  // one small ship
  vec3 q=p-vec3(-.62,-.93,1.6);q.xy=rot(-.5)*q.xy;float s=max(sdBox(q,vec3(.055,.008,.016)),0.)-.004;s=min(s,sdBox(q-vec3(-.03,.012,0),vec3(.018,.01,.006))-.002);d=min(d,s);
  return d;
}
Mat mat(vec3 p,vec3 n){float w=fbm(p*9.,4);vec3 q=p-vec3(-.62,-.93,1.6);q.xy=rot(-.5)*q.xy;if(length(q)<.09)return Mat(vec3(.35),.4,.6,q.x<-.05?vec3(.5,.8,1.)*30.:vec3(0));return Mat(vec3(.10,.085,.11)*(1.+w),.8,0.,vec3(0));}
vec3 sky(vec3 rd,bool seen){return seen?vec3(0):vec3(.01,.008,.02);}
vec3 lights(vec3 p,vec3 n,vec3 v,Mat m){return lamp(p,n,v,m,vec3((rnd()-.5)*1.6,.14+(rnd()-.5)*.5,-.9),.12,vec3(1.,.38,.72)*34.)+sun(p,n,v,m,vec3(-.5,.8,.7),.1,vec3(.35,.45,.9)*.5);}
vec4 gas(vec3 p,vec3 rd){return vec4(0);}
#include core
vec3 shade(vec2 uv){
  vec3 ro=vec3(0,0,6),rd=look(uv,ro,vec3(0),1.5);
  float d=slot(uv);vec3 c;
  if(d<0.){c=iris(uv);c*=smoothstep(0.,-.05,d)*.75+.25;c+=vec3(1.,.55,.9)*exp(d*60.)*.9;}
  else{c=out_(uv,rd,d);c+=vec3(1.,.36,.85)*(exp(-d*75.)*2.2+exp(-d*13.)*.28);}
  c+=vec3(1.,.86,1.)*exp(-pow(d/.0028,2.))*6.;
  vec2 q=uv-E0;float sx=abs(q.x)-.63;
  if(sx>-.10){float k=crack(vec2(q.x,q.y),sign(q.x)*3.);c+=smoothstep(-.09,.03,sx)*(vec3(1.,.6,1.)*exp(-k*k/(.0016*.0016))*4.*exp(-max(sx,0.)*7.)+vec3(.9,.3,.9)*exp(-k*70.)*.4*exp(-max(sx,0.)*6.));}
  float t;if(march(ro,rd,FAR,t))c=trace(ro,rd,1);
  return c;
}
