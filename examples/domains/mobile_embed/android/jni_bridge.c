#include <jni.h>
#include "libbazic_core.h"

JNIEXPORT jlong JNICALL
Java_dev_baziclang_app_BazicCore_version(JNIEnv *env, jclass clazz) {
    (void)env;
    (void)clazz;
    return (jlong)bazic_core_version();
}

JNIEXPORT jlong JNICALL
Java_dev_baziclang_app_BazicCore_scoreRisk(JNIEnv *env, jclass clazz, jlong creditScore, jlong debtRatioPct) {
    (void)env;
    (void)clazz;
    return (jlong)bazic_score_risk((int64_t)creditScore, (int64_t)debtRatioPct);
}

JNIEXPORT jdouble JNICALL
Java_dev_baziclang_app_BazicCore_compoundBalance(JNIEnv *env, jclass clazz, jdouble principal, jdouble rate, jlong periods) {
    (void)env;
    (void)clazz;
    return (jdouble)bazic_compound_balance((double)principal, (double)rate, (int64_t)periods);
}
