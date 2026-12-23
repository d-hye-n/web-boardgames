//@post {"bloom":0.17,"expo":1.12,"sat":1.12}
#define FAR 24.
#define AIR 1
// rings of gold turning round a white heart, with six wings of light
const vec3 C=vec3(0,.10,0);
int id;float glow;
float rune(float s,float y,float k){ // little marks cut along a ring
  vec3 h=h33(vec3(k,3.,9.));float d=abs(s-(h.x-.5)*.05)+step(.034,abs(y));
  d=min(d,abs(y-(h.y-.5)*.05)+step(.030,abs(s)));d=min(d,abs(length(vec2(s,y-(h.z-.5)*.03))-.018-.008*h.x));return d;
}
float band(vec3 p,float R,float w,float h,float N){
  float r=length(p.xz),a=atan(p.z,p.x);vec2 q=vec2(r-R,p.y);
  float cell=TAU*R/N,k=floor(a/TAU*N),s=(fract(a/TAU*N)-.5)*cell;
  float hh=h*(1.-.0*s);float d=max(abs(q.x)-w*(1.-.55*pow(abs(q.y)/h,2.)),abs(q.y)-hh)-.006; // a blade: thick in the middle
  d=max(d,.007-abs(abs(q.y)-h*.70)-max(0.,w*.2-abs(q.x)));
  float big=TAU*R/(N/6.),bs=(fract(a/TAU*N/6.)-.5)*big;
  d=min(d,length(vec3(bs,q.y,abs(q.x)-w*.9)*vec3(1.,1.,1.4))-h*.34);              // set stones
  d=min(d,max(abs(length(vec2(bs,q.y))-h*.50)-.010,abs(q.x)-w-.012));
  d=min(d,max(sdBox2(vec2(bs,abs(q.y)-h),vec2(.05-(abs(q.y)-h)*.55,.075)),abs(q.x)-w*.35)*.8); // points
  float ru=rune(s,q.y*.11/h,k)*h/.11;glow=(ru<.0050&&abs(q.y)<h*.62&&abs(bs)>h*.62)?1.:0.;
  if(length(vec2(bs,q.y))<h*.36)glow=2.;
  return d;
}
vec3 q1(vec3 p){p-=C;p.xy=rot(.46)*p.xy;p.yz=rot(1.06)*p.yz;return p;}
vec3 q2(vec3 p){p-=C;p.xy=rot(-.78)*p.xy;p.yz=rot(.80)*p.yz;return p;}
vec3 q3(vec3 p){p-=C;p.xy=rot(1.15)*p.xy;p.yz=rot(-.62)*p.yz;return p;}
vec3 q4(vec3 p){p-=C;p.xy=rot(-.07)*p.xy;p.yz=rot(.22)*p.yz;return p;}
float map(vec3 p){
  float d=1e5,e,g=0.;id=0;
  e=band(q1(p),1.30,.045,.105,72.);if(e<d){d=e;id=1;g=glow;}
  e=band(q2(p),.96,.038,.085,54.);if(e<d){d=e;id=2;g=glow;}
  e=band(q3(p),.66,.030,.065,42.);if(e<d){d=e;id=3;g=glow;}
  e=band(q4(p),1.86,.042,.070,108.);if(e<d){d=e;id=4;g=glow;}
  e=length(p-C)-.085;if(e<d){d=e;id=9;}
  glow=g;return d;
}
Mat mat(vec3 p,vec3 n){
  map(p);if(id==9)return Mat(vec3(0),1.,0.,vec3(1.,.93,.80)*34.);
  if(glow==1.)return Mat(vec3(.2),.6,0.,vec3(1.,.62,.22)*3.6);
  if(glow==2.)return Mat(vec3(.05,.2,.5),.12,0.,vec3(.10,.42,1.)*2.6);
  float w=fbm(p*6.,4),s=noise(p*46.);
  return Mat(mix(vec3(1.,.70,.31),vec3(.80,.42,.16),smoothstep(-.1,.6,w)),.21+.13*sat(w+.4)+.03*s,1.,vec3(0));
}
vec3 back(vec3 rd){return stars(rd,1.)+nebula(rd,vec3(.03,.11,.44),vec3(.15,.04,.36),4.4)*.65;}
vec3 sky(vec3 rd,bool seen){
  if(seen)return vec3(0);
  vec3 c=nebula(rd,vec3(.1,.2,.6),vec3(.3,.12,.5),4.4)*.5+vec3(.010,.016,.045);
  c+=vec3(.65,.82,1.25)*2.4*smoothstep(.80,.97,dot(rd,normalize(vec3(-.6,.7,.5))));
  c+=vec3(1.4,.85,.45)*2.*smoothstep(.80,.97,dot(rd,normalize(vec3(.9,.1,.45))));
  c+=vec3(1.2,.7,.35)*.8*smoothstep(.7,.97,dot(rd,normalize(vec3(-.1,-.8,.6))));
  return c;
}
vec3 lights(vec3 p,vec3 n,vec3 v,Mat m){
  if(id==9)return vec3(0);
  return lamp(p,n,v,m,C,.12,vec3(1.,.84,.58)*8.)+sun(p,n,v,m,vec3(-.6,.7,.6),.16,vec3(.6,.78,1.25)*2.)+sun(p,n,v,m,vec3(.8,.1,.7),.2,vec3(1.3,.8,.4)*1.2);
}
vec4 gas(vec3 p,vec3 rd){return vec4(0);}
#include core
// one wing: an arm with long feathers hanging from it, laid over each other
vec3 wing(vec2 p,vec2 a,vec2 b,vec2 c,float L,float a0,float a1,float seed){
  vec3 col=vec3(0);const int N=19;
  for(int i=0;i<N;i++){float f=float(i)/float(N-1);
    vec2 root=mix(mix(a,b,f),mix(b,c,f),f);float an=mix(a0,a1,pow(f,1.25)),len=L*(.50+.62*sin(PI*(.12+.70*f)))*(.95+.08*h11(float(i)+seed));
    vec2 d=vec2(cos(an),sin(an)),q=p-root;float x=dot(q,d)/len,y=dot(q,vec2(-d.y,d.x))/len;y-=.13*x*x-.06*x;
    if(x<-.04||x>1.02)continue;
    float w=.082*pow(sat(x*5.),.5)*pow(sat(1.-x),.42)*(1.-.25*x);float e=abs(y)-w;
    float in_=smoothstep(.006,-.010,e);float fade=smoothstep(-.03,.25,x)*(1.-.55*x);
    float barb=.72+.28*sin((abs(y)*2.2-x)*170.);
    float v=in_*(.10+.22*smoothstep(-w,w,y)*barb)*fade+exp(-pow(e/.0055,2.))*.62*fade+exp(-pow(y/.0042,2.))*.55*step(x,.96)*fade;
    vec3 h=mix(vec3(1.,.80,.50),vec3(.34,.60,1.),smoothstep(.0,.62,x*.75+.35*f));h=mix(h,vec3(.45,.30,1.),smoothstep(.75,1.25,x+.35*f)*.7);
    col=mix(col,vec3(0),in_*.42*fade)+h*v;}
  return col;
}
vec3 wings(vec2 p){
  p.x=abs(p.x);vec3 c=vec3(0);
  c+=wing(p,vec2(.03,-.02),vec2(.16,-.20),vec2(.40,-.24),.46,-1.75,-.62,40.)*.62;
  c+=wing(p,vec2(.03,.00),vec2(.34,.10),vec2(.60,.02),.46,-1.40,-.10,20.)*.80;
  c+=wing(p,vec2(.03,.02),vec2(.22,.36),vec2(.56,.36),.50,-.95,.62,0.)*1.0;
  return c;
}
vec3 shade(vec2 uv){
  vec3 ro=vec3(0,-.62,6.4),ta=vec3(0,.02,0);vec3 rd=look(uv,ro,ta,1.50);
  vec3 cd=normalize(C-ro),r=normalize(cross(cd,vec3(0,1,0))),u=cross(r,cd);
  vec2 q=vec2(dot(rd,r),dot(rd,u))/dot(rd,cd)*1.62;
  float l=length(q),a=atan(q.y,q.x);
  vec3 w=wings(q);vec3 c=back(rd)*(1.-.6*sat(dot(w,vec3(1.))));
  float ray=pow(sat(.5+.5*noise(vec3(cos(a),sin(a),0.)*7.)),3.)+.6*pow(sat(.5+.5*noise(vec3(cos(a),sin(a),3.)*19.)),4.);
  c+=vec3(1.,.72,.38)*.0017/(l*l+.004)*(.6+1.4*ray)+vec3(.16,.34,1.)*.012/(l+.10)*(.4+1.6*ray);
  c+=w*1.55;
  float rp=pow(sat(.5+.5*cos(l*70.)),40.)*smoothstep(.44,.56,l)*exp(-l*1.9);c+=vec3(.4,.65,1.)*rp*.42*(.2+.9*sat(noise(vec3(q*4.,2.))+.4));
  float t;bool hit=march(ro,rd,FAR,t);
  if(hit)c=trace(ro,rd,3);
  return c+vec3(1.,.8,.5)*.0007/(l*l+.0012);
}
