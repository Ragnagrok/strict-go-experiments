# wrong sessions out of n = changes x reps; the changes differ in how hard they are; permutation within each change
import random,sys,statistics as st
random.seed(1)
def draw(p,reps,ch,sd):
    out=[]
    for i in range(ch):
        out.append(sum(random.random()<min(.98,max(.02,p*sd[i])) for _ in range(reps)))
    return out
def pval(a,b,reps,N=300):
    d=sum(a)-sum(b); k=0
    for _ in range(N):
        s=0
        for x,y in zip(a,b):
            t=[1]*(x+y)+[0]*(2*reps-x-y); random.shuffle(t); s+=sum(t[:reps])-sum(t[reps:])
        k+=s>=d
    return (k+1)/(N+1)
for reps in (int(sys.argv[1]),):
    for pa,pb in ((.5,.5),(.5,.35),(.5,.25),(.5,.2),(.4,.2),(.4,.15),(.3,.1)):
        hit=0;R=250;ds=[]
        for _ in range(R):
            sd=[random.uniform(.3,1.7) for _ in range(12)]
            a=draw(pa,reps,12,sd);b=draw(pb,reps,12,sd)
            hit+=pval(a,b,reps)<=.025; ds.append(sum(a)-sum(b))
        print(12*reps,pa,pb,'found',round(hit/R,2),'mean diff',round(st.mean(ds),1))
