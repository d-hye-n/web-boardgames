//@post {"bloom":0.2,"expo":1.1,"sat":1.1}
// something vast that hides the stars
#define FAR 30.
#define AIR 1
float map(vec3 p){return 1e5;} Mat mat(vec3 p,vec3 n){return Mat(vec3(0),1.,0.,vec3(0));} vec3 lights(vec3 p,vec3 n,vec3 v,Mat m){return vec3(0);} vec4 gas(vec3 p,vec3 rd){return vec4(0);} vec3 sky(vec3 rd,bool s){return vec3(0);}
float shape(vec2 p){float n=.075*fbm(vec3(p*2.4,3.),6);p.x=abs(p.x);
  float d=length((p-vec2(0,.055))*vec2(1.18,.92))-.150;d=smin(d,length((p-vec2(.0,-.52))*vec2(.60,1.))-.40,.22);return d+n;}
vec3 shade(vec2 uv){
  vec3 rd=look(uv,vec3(0),vec3(0,0,-1),1.5);
  vec3 q=vec3(uv*2.1,1.7);vec3 w=vec3(fbm(q+1.,5),fbm(q+5.,5),fbm(q+9.,5));
  float d=shape(uv+.05*w.xy),n=.5+.5*fbm(q*1.6+w*1.8,7),r=ridge(q*1.3+w*1.4,7);
  vec3 c=stars(rd,1.1)*.9+nebula(rd,vec3(.02,.07,.30),vec3(.10,.03,.26),7.7)*.8;
  float l=length(uv-vec2(0,.02));
  c+=vec3(.10,.24,.80)*exp(-l*l*7.)*.75*(.25+n*n*1.6)+vec3(.30,.16,.80)*pow(r,4.)*exp(-l*2.6)*.75;
  float in_=smoothstep(.035,-.05,d);c*=1.-.965*in_;
  c+=vec3(.22,.45,1.)*exp(-pow((d-.004)/.018,2.))*.55*n*smoothstep(-.35,.15,uv.y)+vec3(.12,.25,.7)*exp(-abs(d)*16.)*.14;
  c=mix(c,vec3(.018,.032,.085)*(.5+n),smoothstep(-.18,-.55,uv.y+.10*w.z)*.85);
  return c;
}
