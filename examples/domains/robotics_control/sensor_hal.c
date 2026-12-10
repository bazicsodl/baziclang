#include <stdint.h>

/* Simulated 1-DOF robotic joint hardware abstraction layer (HAL). */
static double g_angle_deg = 0.0;
static double g_velocity_dps = 0.0;
static double g_torque_cmd = 0.0;

void hal_joint_init(double initial_angle) {
    g_angle_deg = initial_angle;
    g_velocity_dps = 0.0;
    g_torque_cmd = 0.0;
}

double hal_joint_read_angle(void) {
    return g_angle_deg;
}

void hal_joint_set_torque(double torque) {
    if (torque > 50.0) torque = 50.0;
    if (torque < -50.0) torque = -50.0;
    g_torque_cmd = torque;
}

void hal_joint_step(double dt) {
    /* Simple damped rigid-body joint dynamics: J*a + b*v = tau */
    double damping = 1.8;
    double accel = g_torque_cmd - damping * g_velocity_dps;
    g_velocity_dps += accel * dt;
    g_angle_deg += g_velocity_dps * dt;
}
