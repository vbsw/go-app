/*
 *          Copyright 2026, Vitali Baumtrok.
 * Distributed under the Boost Software License, Version 1.0.
 *     (See accompanying file LICENSE or copy at
 *        http://www.boost.org/LICENSE_1_0.txt)
 */

#ifndef TESTHELPER_H
#define TESTHELPER_H

#include <stddef.h> // size_t
#include <stdint.h> // uint32_t

#ifdef __cplusplus
extern "C" {
#endif

typedef struct {
	void **data, **names;
	char *err_str;
	size_t length, index;
	uint32_t err1, err2;
	int32_t pass;
} app_module_func_params_t;

extern const char *const module_0_name;
extern const char *const module_a_name;
extern const char *const module_b_name;
extern const char *const module_c_name;

void module_0_check_ptr(void *func, void *name, int *ok);
void module_0_init(app_module_func_params_t *params);
void module_a_init(app_module_func_params_t *params);
void module_b_init(app_module_func_params_t *params);
void module_c_init(app_module_func_params_t *params);

#ifdef __cplusplus
}
#endif

#endif /* TESTHELPER_H */
