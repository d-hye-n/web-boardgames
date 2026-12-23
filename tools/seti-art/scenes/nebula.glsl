//@post {"bloom":0.16,"expo":1.15,"sat":1.15}
// a living cloud, wider than a star, with hearts of light
const vec3 HRT[5]=vec3[5](vec3(-.42,.78,.25),vec3(.12,1.12,.1),vec3(.52,.70,.3),vec3(-.02,.42,.45),vec3(.24,.10,-.05));
vec3 hue(int i){return i==0||i==4?vec3(1.,.16,.48):i==1||i==3?vec3(1.,.58,.12):vec3(.14,.5,1.);}
mat2 LEAN;
float near_; // how far to the nearest membrane
vec4 cloud(vec3 p){
  p.xy=LEAN*p.xy;near_=.09;
  if(length(p-vec3(0,-.35,0))>3.3)return vec4(0);
  vec3 q=p*.85;vec3 w=vec3(fbm(q+2.,3),fbm(q+7.,3),fbm(q+11.,3));
  float fine=fbm(p*3.1+w*1.6,4),dust=fbm(p*1.7+w*1.2+4.,4);
  vec3 e=vec3(0);float den=0.;
  // the bell: thin skins one inside another
  vec3 b=p-vec3(0,.62,0);b.xz*=1.+.10*sin(p.y*3.+1.);float a=atan(b.z,b.x);
  float r=length(b*vec3(.84,1.02,.9))+.17*w.x+.05*fine;
  float hem=p.y-.30+.16*sin(a*6.+w.y*3.)+.07*sin(a*13.);
  float up=smoothstep(-.25,.25,hem);
  for(int k=0;k<4;k++){float f=float(k);float c=1.15-f*.2+.05*f*w.z;float d=abs(r-c)/(1.-.05*f);near_=min(near_,d+.4*max(0.,-hem));
    float m=exp(-d/(.009+.006*f))*up*(k==0?1.:.6);
    float rib=pow(sat(1.-abs(sin(a*(9.+f*4.)+w.x*5.+p.y*2.))),6.);
    vec3 col=mix(vec3(.16,.48,1.),vec3(.62,.16,1.),smoothstep(-.35,.55,w.y+.35*(p.y-.7)+.2*f));col=mix(col,vec3(1.,.25,.62),smoothstep(.05,.5,w.z+.25*fine));
    e+=col*m*(.55+3.2*rib+1.6*pow(sat(fine+.45),3.));den+=m*.35;}
  // gas held inside it
  float in_=smoothstep(1.15,.55,r)*smoothstep(-.35,.35,hem);
  float g=in_*pow(sat(.5+fine*.9),3.);e+=mix(vec3(.10,.16,.7),vec3(.6,.10,.55),sat(w.z+.5))*g*.55;den+=g*.5*smoothstep(-.1,.4,dust);
  // ribbons that trail behind
  for(int i=0;i<13;i++){float f=float(i),y=.42-p.y;if(y<0.||y>3.4)continue;
    float an=f*2.4+.5,R0=.16+.78*sqrt(h11(f+3.));float s=h11(f*7.+1.);
    vec2 c=vec2(cos(an),sin(an)*.8)*R0*(1.+.22*y)+vec2(.20*sin(y*(1.3+s)+f*1.3)+.16*y*sin(f*2.2),.18*cos(y*1.4+f))+w.xz*.20*min(y,1.4);
    vec2 v=rot(f*1.1+y*(.9+.8*s)+w.y*1.5)*(p.xz-c);
    float wide=mix(.20,.05,sat(y/3.))*(1.+.4*sin(y*5.+f));float dd=abs(v.y+.05*sin(v.x*14.+y*3.));
    if(abs(v.x)<wide*2.2)near_=min(near_,dd+.012);else near_=min(near_,length(v)*.6);
    float m=exp(-dd/.010)*exp(-pow(v.x/wide,2.))*smoothstep(0.,.25,y)*smoothstep(3.3,1.,y);
    float edge=exp(-pow((abs(v.x)-wide*.9)/.016,2.))*exp(-dd/.016)*smoothstep(0.,.25,y)*smoothstep(3.4,1.2,y);
    vec3 col=mix(vec3(.10,.66,1.),vec3(.35,.22,1.),h11(f*3.));col=mix(col,vec3(.9,.2,.8),h11(f*11.)*.45);
    e+=col*(m*(1.1+1.2*sat(fine+.3))+edge*2.6);den+=m*.25;}
  for(int i=0;i<5;i++){vec3 d=p-HRT[i];float l2=dot(d,d);e+=hue(i)*(.030/(l2+.012))*(g*1.6+den*.25+.018);if(l2<.12)near_=min(near_,.04);}
  return vec4(e,den);
}
float map(vec3 p){return 1e5;} Mat mat(vec3 p,vec3 n){return Mat(vec3(0),1.,0.,vec3(0));} vec3 lights(vec3 p,vec3 n,vec3 v,Mat m){return vec3(0);} vec4 gas(vec3 p,vec3 rd){return vec4(0);}
vec3 sky(vec3 rd,bool s){return stars(rd,1.)+nebula(rd,vec3(.03,.11,.42),vec3(.20,.03,.30),2.7)*.9;}
vec3 shade(vec2 uv){
  LEAN=rot(.34);
  vec3 ro=vec3(.4,-1.1,6.2),ta=vec3(-.10,-.02,0);vec3 rd=look(uv,ro,ta,1.70);
  vec3 L=vec3(0),T=vec3(1);float t=3.4+.09*rnd();
  for(int i=0;i<190;i++){vec4 g=cloud(ro+rd*t);float dt=clamp(near_*.42,.007,.075);float s=dt*(.6+.8*rnd());L+=T*g.rgb*s*3.6;T*=exp(-g.a*s*1.5);t+=s;if(t>9.6)break;}
  vec3 c=L+T*sky(rd,true);
  for(int i=0;i<5;i++){vec3 at=HRT[i];at.xy=at.xy*LEAN;vec3 d=at-ro;float k=dot(d,rd);float l=length(d-rd*k);vec3 h=hue(i);
    c+=mix(h,vec3(1),.7)*exp(-l*l/(.024*.024))*9.+h*(.0042/(l*l+.0022));}
  // a small world with a ring, dark against it
  vec3 pc=vec3(1.18,-.74,2.2)-ro;float k=dot(pc,rd);vec3 q=rd*k-pc;float l=length(q),R=.085;
  if(l<R){vec3 n=normalize(rd*(k-sqrt(R*R-l*l))-pc);float bn=.75+.5*fbm(vec3(n.x*.8,n.y*7.,n.z*.8),4);c=vec3(.62,.52,1.)*bn*pow(sat(dot(n,normalize(vec3(-.8,.75,-.35)))),1.1)*1.1+vec3(.004,.006,.014);}
  { vec3 rn=normalize(vec3(.25,.92,.30));float kk=dot(pc,rn)/dot(rd,rn);vec3 w=rd*kk-pc;float rr=length(w)/R;if(rr>1.35&&rr<2.35&&!(l<R&&kk>k)){float bd=.4+.6*sat(.5+noise(vec3(rr*13.,1.,2.)));float sh=1.-.9*step(length(w-dot(w,normalize(vec3(.8,-.75,.35)))*normalize(vec3(.8,-.75,.35))),R)*step(0.,dot(w,vec3(.8,-.75,.35)));c=mix(c,vec3(.75,.62,1.)*bd*sh*.75,.62*smoothstep(1.35,1.45,rr)*smoothstep(2.35,2.2,rr));}}
  return c;
}
