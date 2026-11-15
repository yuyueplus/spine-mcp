#pragma once

typedef struct PhysicsSample {
    float x, y, angle, vx, vy, omega;
    int visible;
} PhysicsSample;

typedef struct PhysicsBody {
    float x, y, angle, vx, vy, omega, radius, density, friction, restitution;
    float linear_damping, angular_damping, spawn;
    unsigned int category, mask;
} PhysicsBody;

typedef struct PhysicsSegment {
    float ax, ay, bx, by, radius, friction, restitution;
    unsigned int category, mask;
} PhysicsSegment;

int physics_bake(const PhysicsBody* bodies, int body_count,
    const PhysicsSegment* segments, int segment_count,
    float gx, float gy, float units, int fps, int step_hz, int substeps,
    int frames, PhysicsSample* out);
