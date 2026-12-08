#pragma once
#include <algorithm>
#include <cmath>

// GPU version of internal/crt: the same three profiles, evaluated per output
// pixel of the viewport instead of on a CPU raster. GLSL ES 1.00 (GLES2).
// The shader text between the CRT-GLSL markers is internal/crt/shader.glsl;
// a Go test keeps the two identical. Desktop hosts use the same file.
namespace crt {

constexpr char kFragmentShader[] = R"glsl(// CRT-GLSL-BEGIN
#ifdef GL_ES
#ifdef GL_FRAGMENT_PRECISION_HIGH
precision highp float;
#else
precision mediump float;
#endif
#endif
varying vec2 vTexCoord;
uniform sampler2D uTexture;
uniform vec2 uSource;    // unfiltered frame, texels
uniform int uMode;       // 1 Lottes Fast, 2 Hyllian, 3 Pi
uniform float uStrength; // scanline strength for this vertical scale

vec3 toLinear(vec3 c) {
    return mix(c / 12.92, pow((c + 0.055) / 1.055, vec3(2.4)), step(vec3(0.04046), c));
}
vec3 toDisplay(vec3 c) {
    c = clamp(c, 0.0, 1.0);
    return mix(12.92 * c, 1.055 * pow(c, vec3(1.0 / 2.4)) - 0.055, step(vec3(0.0031309), c));
}
vec3 texel(float x, float y) {
    x = clamp(x, 0.0, uSource.x - 1.0);
    return toLinear(texture2D(uTexture, vec2((x + 0.5) / uSource.x, (y + 0.5) / uSource.y)).rgb);
}
float smooth01(float x) {
    x = clamp(x, 0.0, 1.0);
    return x * x * (3.0 - 2.0 * x);
}
// Horizontal weights of taps base-1 .. base+2.
vec4 horizontal(float f) {
    vec4 d = vec4(f + 1.0, f, f - 1.0, f - 2.0);
    if (uMode == 1) {
        vec4 w = exp2(-3.2 * d * d);
        return w / dot(w, vec4(1.0));
    }
    if (uMode == 2) {
        vec4 a = abs(d);
        vec4 nearTap = 1.0 + a * a * (1.5 * a - 2.5);
        vec4 farTap = 2.0 + a * (-4.0 + a * (2.5 - 0.5 * a));
        return mix(nearTap, farTap, step(vec4(1.0), a));
    }
    float m = smooth01((f - 0.24) / 0.52);
    return vec4(0.0, 1.0 - m, m, 0.0);
}
vec3 scanline(float y, float base, vec4 w) {
    vec3 a = texel(base - 1.0, y);
    vec3 b = texel(base, y);
    vec3 c = texel(base + 1.0, y);
    vec3 d = texel(base + 2.0, y);
    vec3 v = a * w.x + b * w.y + c * w.z + d * w.w;
    if (uMode == 2) v = max(min(b, c), min(max(b, c), v)); // no ringing
    return v;
}
float raisedCosine(float d) {
    return (0.5 + 0.5 * cos(6.2831853 * min(0.5, d * 0.64))) * 1.28;
}
// A brighter line draws a wider beam, in eight steps as on the CPU.
float beam(float d, vec3 line) {
    float level = min(7.0, floor(max(line.r, max(line.g, line.b)) * 7.998));
    float width = 0.28 + 0.19 * level / 7.0;
    float d2 = d * d;
    return exp(-d2 / (2.0 * width * width)) * (1.0 - d2 * d2) / (2.38 * width);
}
void main() {
    vec2 position = vTexCoord * uSource - 0.5;
    vec2 base = floor(position);
    vec2 f = position - base;
    vec4 w = horizontal(f.x);
    vec3 first = scanline(clamp(base.y, 0.0, uSource.y - 1.0), base.x, w);
    vec3 second = scanline(clamp(base.y + 1.0, 0.0, uSource.y - 1.0), base.x, w);
    float a, b;
    if (uMode == 1) {
        a = raisedCosine(f.y);
        b = raisedCosine(1.0 - f.y);
    } else if (uMode == 2) {
        a = beam(f.y, first);
        b = beam(1.0 - f.y, second);
    } else {
        float energy = 1.0 + 0.11 * cos(6.2831853 * f.y);
        b = smooth01(f.y) * energy;
        a = energy - b;
    }
    float s = uStrength;
    float weightA = (1.0 - f.y) * (1.0 - s) + a * s;
    float weightB = f.y * (1.0 - s) + b * s;
    gl_FragColor = vec4(toDisplay(first * weightA + second * weightB), 1.0);
}
// CRT-GLSL-END
)glsl";

// Scanlines fade in as each source line gets more than one output row, and
// fade out where the line pattern would alias (same as internal/crt).
inline float strength(int sourceHeight, int outputHeight) {
    if (sourceHeight <= 0 || outputHeight <= 0) return 0.0F;
    const double scale = double(outputHeight) / double(sourceHeight);
    double x = std::clamp((scale - 1.05) / 1.25, 0.0, 1.0);
    const double footprint = 3.14159265358979323846 / scale;
    return float(x * x * (3.0 - 2.0 * x) * std::max(0.0, std::sin(footprint) / footprint));
}

} // namespace crt
