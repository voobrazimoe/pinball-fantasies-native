package io.github.voobrazimoe.trilogy;
public final class TouchSettingsTest {
    static void check(boolean b) { if(!b) throw new AssertionError(); }
    public static void main(String[] args) {
        FantasiesGame game=new FantasiesGame(false);
        TouchSettings s=new TouchSettings();
        // Defaults keep the original look: medium zones, default overlay strength, full volume, black sides.
        check(s.zoneSize==TouchSettings.MEDIUM && s.zoneScale()==1 && s.alpha(0x73)==0x73 && s.alpha(0x1a)==0x1a);
        check(s.gain()==TouchSettings.UNITY_GAIN && !s.sideFill);
        s.opacity(-10); check(s.opacity==0 && s.alpha(0x73)==0);
        s.opacity(10); check(s.opacity==100 && s.alpha(0x73)==0xe6 && s.alpha(0xff)==255);
        s.volume(-1); check(s.volume==90 && s.gain()<TouchSettings.UNITY_GAIN && s.gain()>TouchSettings.UNITY_GAIN*3/4);
        s.volume(-20); check(s.volume==0 && s.gain()==0);
        s.volume(20); check(s.volume==100);
        s.zoneSize(7); check(s.zoneSize==TouchSettings.LARGE && s.zoneScale()>1);
        s.zoneSize(-3); check(s.zoneSize==TouchSettings.SMALL && s.zoneScale()<1);
        s.opacity=63; s.volume=1000; s.zoneSize=9; s.sanitize();
        check(s.opacity==50 && s.volume==100 && s.zoneSize==TouchSettings.LARGE);
        for(int t=1;t<=4;t++) {
            int c=game.sideColour(t);
            int r=(c>>16)&0xff, g=(c>>8)&0xff, b=c&0xff;
            // Muted, yet visibly not black on a phone screen.
            check((c>>>24)==0xff && Math.max(r,Math.max(g,b))>=0x50 && Math.max(r,Math.max(g,b))<0x68 && Math.max(r,Math.max(g,b))-Math.min(r,Math.min(g,b))<0x30);
            for(int u=1;u<t;u++) check(game.sideColour(u)!=c);
        }
        check(game.sideColour(0)==0xff000000);
        // The renderer's clear colour: only with the setting on, in landscape, in a table's modes.
        TouchSettings fill=new TouchSettings();
        SemanticUi ui=new SemanticUi(game);
        ui.update(SemanticUi.ATTRACT,3,0);
        check(fill.clearColour(ui,true)==0xff000000);
        fill.sideFill=true;
        check(fill.clearColour(ui,true)==game.sideColour(3) && fill.clearColour(ui,false)==0xff000000);
        for(int mode:new int[]{SemanticUi.PLAYING,SemanticUi.PAUSED,SemanticUi.QUESTION,SemanticUi.GAME_END,SemanticUi.INITIALS,SemanticUi.ENTRY_WAIT}) {
            ui.update(mode,3,0); check(fill.clearColour(ui,true)==game.sideColour(3));
        }
        for(int mode:new int[]{SemanticUi.STARTUP,SemanticUi.SELECTOR,SemanticUi.SELECTOR_TEXT,SemanticUi.OPTIONS}) {
            ui.update(mode,3,0); check(fill.clearColour(ui,true)==0xff000000);
        }
        ui.update(SemanticUi.PLAYING,0,0); check(fill.clearColour(ui,true)==0xff000000);
        // One geometry serves drawing and hit-testing, and each preset changes it monotonically.
        float[][] displays={{1080,2400,0,172,1080,2055,3},{2400,1080,480,0,1440,1080,3},{1920,1080,240,0,1440,1080,2}};
        for(float[] v:displays) {
            InteractionGeometry.Rect vp=new InteractionGeometry.Rect(v[2],v[3],v[2]+v[4],v[3]+v[5]);
            InteractionGeometry[] g=new InteractionGeometry[3];
            for(int i=0;i<3;i++) g[i]=new InteractionGeometry(v[0],v[1],24,48,36,48,v[6],vp,383,TouchSettings.scale(i));
            InteractionGeometry legacy=new InteractionGeometry(v[0],v[1],24,48,36,48,v[6],vp,383);
            check(legacy.left.width()==g[1].left.width() && legacy.left.height()==g[1].left.height());
            check(g[0].left.width()<g[1].left.width() && g[1].left.width()<g[2].left.width());
            check(g[0].left.height()<g[1].left.height() && g[1].left.height()<g[2].left.height());
            for(InteractionGeometry x:g) {
                check(!x.left.overlaps(x.right) && x.left.right<x.right.left);
                check(!x.nudge.overlaps(x.leftGuard) && !x.nudge.overlaps(x.rightGuard));
                check(!x.plunger.overlaps(x.leftGuard) && !x.plunger.overlaps(x.rightGuard));
                check(x.plunger.height()>0 && x.nudge.height()>0);
            }
            Controls c=new Controls((k,a,b)->{},(ms,r)->{});
            c.zoneScale=TouchSettings.scale(TouchSettings.LARGE);
            c.geometry(v[0],v[1],24,48,36,48,8,300,v[6],vp,383);
            check(c.region(Controls.LEFT).width()==g[2].left.width());
            InteractionGeometry.Rect r=c.region(Controls.RIGHT);
            check(c.hit(r.cx(),r.cy())==Controls.RIGHT);
        }
        System.out.println("PASS: touch zone presets, overlay opacity, master volume curve and side colours");
    }
}
