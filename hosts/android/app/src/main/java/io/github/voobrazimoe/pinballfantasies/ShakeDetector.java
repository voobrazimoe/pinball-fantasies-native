package io.github.voobrazimoe.pinballfantasies;

// Framework-free shake policy: a sharp jolt of the phone is one Space nudge.
// Gravity is tracked with a slow low-pass filter, so tilting or turning the phone
// never nudges; only the quick part of the motion counts.
final class ShakeDetector {
    /** Linear acceleration, in m/s², that counts as a deliberate jolt (about 1.3 g). */
    static final float THRESHOLD=13f;
    /** One nudge per jolt: the swing back of the same shake must not nudge again. */
    static final long COOLDOWN_NS=300_000_000L;
    private static final float ALPHA=0.8f;
    private final float[] gravity=new float[3];
    private boolean primed;
    private long last=Long.MIN_VALUE/2;

    /** Feeds one raw accelerometer sample; true when it is a new jolt. */
    boolean sample(float x,float y,float z,long timeNs) {
        if(!primed) {
            gravity[0]=x; gravity[1]=y; gravity[2]=z; primed=true;
            return false;
        }
        gravity[0]=ALPHA*gravity[0]+(1-ALPHA)*x;
        gravity[1]=ALPHA*gravity[1]+(1-ALPHA)*y;
        gravity[2]=ALPHA*gravity[2]+(1-ALPHA)*z;
        float lx=x-gravity[0], ly=y-gravity[1], lz=z-gravity[2];
        if(lx*lx+ly*ly+lz*lz<THRESHOLD*THRESHOLD) return false;
        if(timeNs-last<COOLDOWN_NS) return false;
        last=timeNs;
        return true;
    }

    /** Forgets gravity and the last jolt, e.g. after the sensor was off. */
    void reset() { primed=false; last=Long.MIN_VALUE/2; }
}
