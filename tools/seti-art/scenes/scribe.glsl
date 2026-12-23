//@post {"bloom":0.17,"expo":1.15,"sat":1.12}
#define FAR 26.
#define RELAX .7
#define STEPS 200
#define AIR 18
#define AIRFAR 13.
// a face of stone that writes down the history of the stars
float id;vec3 gc;
const vec3 HUE[7]=vec3[7](vec3(1.,.13,.16),vec3(.66,.24,1.),vec3(.14,.45,1.),vec3(1.,.80,.16),vec3(1.,.42,.06),vec3(.72,.82,1.),vec3(.16,1.,.40));
float glyph(vec2 p,int k){
  if(k==0)return length(p)-.62;
  if(k==1)return max(length(p)-.66,.56-length(p-vec2(.30,.12)));
  if(k==2)return min(abs(p.y-.24-.17*sin(p.x*5.2)),abs(p.y+.24-.17*sin(p.x*5.2)))-.085+max(0.,abs(p.x)-.72);
  if(k==3){float a=atan(p.y,p.x);return length(p)-.50-.17*cos(a*6.);}
  if(k==4){p.y+=.12;return max(abs(p.x)*.866+p.y*.5,-p.y)-.40;}
  if(k==5)return min(max(abs(p.x)-.16,abs(p.y)-.68),max(abs(p.y)-.16,abs(p.x)-.68));
  return min(abs(length(p)-.52)-.10,length(p)-.20);
}
vec3 slabAt(int i){float f=float(i)-3.,k=abs(f),g=sign(f);if(i==3)return vec3(.02,.86,-.35);return vec3(g*(.62+.46*k),.86-.20*k*k*.62-.10*k+.04*sin(float(i)*2.3),-.35+.24*k);}
float rbox_(vec3 p,vec3 b);
float face(vec3 p){
  vec3 q=vec3(abs(p.x),p.yz);
  float d=sdEll(q-vec3(0,.38,-.22),vec3(.70,.82,.70));                          // skull
  d=smin(d,sdEll(q-vec3(0,-.42,-.02),vec3(.50,.62,.52)),.35);                      // jaw
  d=smin(d,sdEll(q-vec3(0,-.80,.30),vec3(.20,.17,.19)),.18);                       // chin
  d=smin(d,sdEll(q-vec3(.33,-.10,.26),vec3(.22,.20,.20)),.20);                     // cheek
  d=smin(d,sdTaper(q,vec3(.06,.235,.52),vec3(.50,.225,.26),.085,.055),.10);        // brow
  d=smax(d,-sdEll(q-vec3(.265,.085,.56),vec3(.20,.105,.16)),.10);                  // socket
  float lid=sdEll(q-vec3(.262,.060,.330),vec3(.165,.100,.150));d=smin(d,lid,.025);  // a shut eye
  d=max(d,-(max(abs(q.y-.020+.18*(q.x-.262)*(q.x-.262)*4.)-.0085,max(abs(q.x-.262)-.150,.35-q.z))));
  d=smin(d,sdTaper(q,vec3(0,.22,.50),vec3(0,-.215,.70),.055,.095),.07);            // nose
  d=smin(d,sdEll(q-vec3(.085,-.235,.585),vec3(.062,.052,.085)),.05);
  d=smin(d,sdEll(q-vec3(.0,-.455,.485),vec3(.215,.045,.100)),.05);                 // lips
  d=smin(d,sdEll(q-vec3(.0,-.545,.475),vec3(.165,.050,.100)),.05);
  d=max(d,-(max(abs(q.y+.500-.05*q.x*q.x*6.)-.008,max(q.x-.20,.42-q.z))));
  d=smin(d,rbox_(q-vec3(.70,-.06,-.20),vec3(.055,.46,.15)),.05);                   // long ears
  return d;
}
float rbox_(vec3 p,vec3 b){return sdBox(p,b-.03)-.03;}
float carve(vec3 p){ // lines cut in the brow and down the cheeks
  vec2 q=vec2(abs(p.x),p.y-.66);float r=length(q);
  float d=min(abs(r-.10),min(abs(r-.165),abs(r-.045)));
  for(int i=0;i<4;i++){float a=.30+float(i)*.42;vec2 e=vec2(sin(a),cos(a));float al=dot(q,e);d=min(d,abs(dot(q,vec2(e.y,-e.x)))+step(al,.185)+step(.29+.04*mod(float(i),2.),al));}
  d=min(d,abs(p.x)+step(p.y,.27)+step(.48,p.y));
  vec2 c=vec2(abs(p.x)-.30,p.y);for(int i=0;i<3;i++){float f=float(i);d=min(d,abs(c.x-f*.055+.03*sin(c.y*7.))+step(c.y,-.62+f*.12)+step(-.10-f*.02,c.y));}
  return d;
}
float map(vec3 p){
  float d=1e5,e;id=1.;
  vec3 h=p-vec3(0,-.10,0);
  if(length(h)<2.2){
    float cr=.0;e=face(h);
    e+=.035*fbm(h*2.6,4)+.010*fbm(h*11.,3);
    float ck=abs(noise(h*1.5+vec3(3.,1.,0.))+.35*noise(h*4.));e+=.030*smoothstep(.028,.0,ck);                       // cracks
    if(h.z>.05)e+=.016*smoothstep(.011,.004,carve(h));
    // one side is breaking up into blocks that float away
    float br=h.x*.78+h.y*.60-.60+.05*noise(h*3.);
    if(br>-.20){const float S=.150;vec3 c0=floor(h/S)+.5;float best=1e5;
      for(int k=0;k<27;k++){vec3 c=c0+vec3(k%3-1,(k/3)%3-1,k/9-1);vec3 m=c*S;float bb=dot(m,vec3(.78,.60,0.))-.60;if(bb<-.10)continue;float hb=h31(c+3.);if(length((m-vec3(0,.38,-.22))/vec3(.70,.82,.70))>1.02||hb<bb*1.05)continue;
        vec3 o=vec3(.70,.50,.12)*max(bb,0.)*(.30+1.7*hb*hb);vec3 f=h-m-o;float tw=bb*2.*(hb-.5);f.xy=rot(tw)*f.xy;f.xz=rot(tw*1.3)*f.xz;best=min(best,sdBox(f,vec3(S*.5*(.96-.45*sat(bb))))-.004);}
      e=max(e,br+.10);e=min(e,best);}
  }else e=length(h)-1.7;
  if(e<d){d=e;id=1.;}
  // seven tablets, one sign on each
  for(int i=0;i<7;i++){vec3 q=p-slabAt(i);float f=float(i)-3.;if(i==3)q.y-=.62;q.xz=rot(f*.16)*q.xz;q.xy=rot(-f*.045)*q.xy;float b=length(q)-.42;if(b>.3){d=min(d,b);continue;}
    q/=1.22;float tp=.150-.030*smoothstep(-.2,.25,q.y);float bx=max(rbox_(q-vec3(0,-.02,0),vec3(tp,.29,.060)),length(vec2(q.x,max(q.y-.10,0.)*.9))-.158)+.022*fbm(q*7.+f,4)+.006*noise(q*40.);float g=glyph((q.xy-vec2(0,.015))/.115,i)*.115;if(q.z>0.)bx=max(bx,-max(g,.030-q.z));bx=max(bx,.006-abs(length(q.xy-vec2(0,.015))-.112)+max(0.,.045-q.z));bx*=1.22;if(bx<d){d=bx;id=2.;}}
  // people with lamps, far below
  return d;
}
Mat mat(vec3 p,vec3 n){
  map(p);float w=fbm(p*5.,5),f=fbm(p*22.,3);vec3 e=vec3(0);
  if(id==2.){
    for(int i=0;i<7;i++){vec3 q=p-slabAt(i);float k=float(i)-3.;if(i==3)q.y-=.62;q.xz=rot(k*.16)*q.xz;q.xy=rot(-k*.045)*q.xy;q/=1.22;if(abs(q.x)<.17&&abs(q.y)<.25&&abs(q.z)<.10){float g=glyph((q.xy-vec2(0,.015))/.115,i)*.115;if(g<.004&&q.z<.050&&q.z>-.01)e=HUE[i]*7.;}}
    return Mat(vec3(.10,.10,.115)*(1.+.8*w),.6,0.,e);}
  vec3 h=p-vec3(0,-.10,0);if(h.z>.05){float c=carve(h);float pu=.55+.45*sin(h.y*5.);e=vec3(.25,.80,1.)*(smoothstep(.0085,.003,c)*4.5)*pu;}
  float mo=smoothstep(.1,.5,w+.4*n.y);
  return Mat(mix(vec3(.17,.165,.175),vec3(.09,.105,.10),mo)*(1.+.5*w+.4*f),.62-.1*f,0.,e);
}
vec3 sky(vec3 rd,bool seen){
  vec3 c=nebula(rd,vec3(.05,.10,.36),vec3(.20,.07,.28),1.9)*.7;if(!seen)return c+vec3(.012,.016,.03);
  return c+stars(rd,1.1);
}
vec3 lights(vec3 p,vec3 n,vec3 v,Mat m){
  vec3 c=sun(p,n,v,m,vec3(-.85,.70,.34),.04,vec3(.80,.90,1.15)*8.5)+sun(p,n,v,m,vec3(.85,.30,-.40),.1,vec3(.55,.30,1.)*11.)+sun(p,n,v,m,vec3(.2,-.5,.8),.4,vec3(.10,.22,.42)*.8);
  int i=int(rnd()*7.);i=min(i,6);vec3 a=slabAt(i);if(i==3)a.y+=.62;c+=lamp(p,n,v,m,a+vec3(0,0,.16),.08,HUE[i]*7.*.13);
  return c;
}
vec4 gas(vec3 p,vec3 rd){
  float n=.5+.5*fbm(p*1.1,4);float d=.018*n+.55*n*n*smoothstep(-.62,-1.45,p.y);
  vec3 l=normalize(vec3(-.85,.62,.42));float s=rnd()<.34?shadow(p,l,6.)*3.:0.;
  return vec4(vec3(.42,.50,.85)*d*.16*s+vec3(.04,.05,.11)*d,d);
}
#include core
vec3 shade(vec2 uv){
  vec3 ro=vec3(.75,-.95,5.2),ta=vec3(.04,.10,0);vec3 rd=look(uv,ro,ta,1.80);
  return trace(ro,rd,2);
}
