package io.github.voobrazimoe.pinballfantasies;
public final class ShakeDetectorTest {
    static void check(boolean b) { if(!b) throw new AssertionError(); }
    public static void main(String[] args) {
        final long ms=1_000_000L;
        ShakeDetector d=new ShakeDetector();
        // Resting flat, then slowly turned on its side: gravity moves, nothing nudges.
        long t=0;
        for(int i=0;i<50;i++,t+=20*ms) check(!d.sample(0,0,9.81f,t));
        for(int i=0;i<=100;i++,t+=20*ms) {
            double a=Math.PI/2*i/100;
            check(!d.sample((float)(9.81*Math.sin(a)),0,(float)(9.81*Math.cos(a)),t));
        }
        for(int i=0;i<50;i++,t+=20*ms) check(!d.sample(9.81f,0,0,t));
        // A sharp jolt nudges once; its swing back inside the cooldown does not.
        check(d.sample(9.81f,22,0,t)); t+=20*ms;
        check(!d.sample(9.81f,-22,0,t)); t+=20*ms;
        for(int i=0;i<20;i++,t+=20*ms) d.sample(9.81f,0,0,t);
        // A second jolt after the cooldown nudges again.
        check(d.sample(9.81f,22,0,t));
        // A gentle bump stays below the threshold.
        t+=1000*ms; for(int i=0;i<20;i++,t+=20*ms) d.sample(9.81f,0,0,t);
        check(!d.sample(9.81f,6,0,t));
        // Reset forgets gravity: the first sample only primes the filter.
        d.reset(); check(!d.sample(0,40,0,t+1000*ms));

        // Controls: a shake nudges only in play with input enabled.
        java.util.List<String> events=new java.util.ArrayList<>();
        java.util.List<Runnable> releases=new java.util.ArrayList<>();
        Controls c=new Controls((k,a,b)->events.add(k+":"+a+":"+b),(m,r)->releases.add(r));
        c.gameplay=false; c.enabled=true; check(!c.shake()); check(events.isEmpty());
        c.gameplay=true; c.enabled=false; check(!c.shake()); check(events.isEmpty());
        c.enabled=true; check(c.shake());
        check(events.contains("0:3:1") && events.contains("1:57:0") && c.held[Controls.NUDGE]);
        releases.remove(0).run(); check(!c.held[Controls.NUDGE] && events.contains("0:3:0"));
        System.out.println("ShakeDetectorTest OK");
    }
}
