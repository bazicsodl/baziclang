package intrinsics

import (
	"baziclang/internal/ast"
	baztypes "baziclang/internal/types"
)

type FunctionSpec struct {
	Name   string
	Params []ast.Type
	Ret    ast.Type
}

func FunctionSpecs(typeAliases map[string]ast.Type) []FunctionSpec {
	raw := []FunctionSpec{
		spec("print", ast.TypeVoid, ast.TypeAny),
		spec("println", ast.TypeVoid, ast.TypeAny),
		spec("str", ast.TypeString, ast.TypeAny),
		spec("len", ast.TypeInt, ast.TypeString),
		spec("contains", ast.TypeBool, ast.TypeString, ast.TypeString),
		spec("starts_with", ast.TypeBool, ast.TypeString, ast.TypeString),
		spec("ends_with", ast.TypeBool, ast.TypeString, ast.TypeString),
		spec("to_upper", ast.TypeString, ast.TypeString),
		spec("to_lower", ast.TypeString, ast.TypeString),
		spec("trim_space", ast.TypeString, ast.TypeString),
		spec("replace", ast.TypeString, ast.TypeString, ast.TypeString, ast.TypeString),
		spec("repeat", ast.TypeString, ast.TypeString, ast.TypeInt),
		spec("parse_int", ast.Type("Result[int,Error]"), ast.TypeString),
		spec("parse_float", ast.Type("Result[float,Error]"), ast.TypeString),
		spec("__std_read_file", ast.Type("Result[string,Error]"), ast.TypeString),
		spec("__std_write_file", ast.Type("Result[bool,Error]"), ast.TypeString, ast.TypeString),
		spec("__std_read_line", ast.Type("Result[string,Error]")),
		spec("__std_read_all", ast.Type("Result[string,Error]")),
		spec("__std_exists", ast.TypeBool, ast.TypeString),
		spec("__std_mkdir_all", ast.Type("Result[bool,Error]"), ast.TypeString),
		spec("__std_remove", ast.Type("Result[bool,Error]"), ast.TypeString),
		spec("__std_list_dir", ast.Type("Result[string,Error]"), ast.TypeString),
		spec("__std_unix_millis", ast.TypeInt),
		spec("__std_sleep_ms", ast.TypeVoid, ast.TypeInt),
		spec("__std_now_rfc3339", ast.TypeString),
		spec("__std_sb_new", ast.TypeString),
		spec("__std_sb_append", ast.TypeString, ast.TypeString, ast.TypeString),
		spec("__std_sb_string", ast.TypeString, ast.TypeString),
		spec("__std_sb_len", ast.TypeInt, ast.TypeString),
		spec("__std_sb_clear", ast.TypeString, ast.TypeString),
		spec("__std_strcat3", ast.TypeString, ast.TypeString, ast.TypeString, ast.TypeString),
		spec("__std_strcat3_int", ast.TypeString, ast.TypeString, ast.TypeInt, ast.TypeString),
		spec("__std_json_escape", ast.TypeString, ast.TypeString),
		spec("__std_json_pretty", ast.Type("Result[string,Error]"), ast.TypeString),
		spec("__std_json_validate", ast.TypeBool, ast.TypeString),
		spec("__std_json_minify", ast.Type("Result[string,Error]"), ast.TypeString),
		spec("__std_json_get_raw", ast.Type("Result[string,Error]"), ast.TypeString, ast.TypeString),
		spec("__std_json_get_string", ast.Type("Result[string,Error]"), ast.TypeString, ast.TypeString),
		spec("__std_json_get_bool", ast.Type("Result[bool,Error]"), ast.TypeString, ast.TypeString),
		spec("__std_json_get_int", ast.Type("Result[int,Error]"), ast.TypeString, ast.TypeString),
		spec("__std_json_get_float", ast.Type("Result[float,Error]"), ast.TypeString, ast.TypeString),
		spec("__std_http_get", ast.Type("Result[string,Error]"), ast.TypeString),
		spec("__std_http_post", ast.Type("Result[string,Error]"), ast.TypeString, ast.TypeString),
		spec("__std_http_serve_text", ast.Type("Result[bool,Error]"), ast.TypeString, ast.TypeString),
		spec("__std_http_get_opts", ast.Type("Result[string,Error]"), ast.TypeString, ast.TypeInt, ast.TypeInt, ast.TypeString, ast.TypeString, ast.TypeBool, ast.TypeString),
		spec("__std_http_post_opts", ast.Type("Result[string,Error]"), ast.TypeString, ast.TypeString, ast.TypeInt, ast.TypeInt, ast.TypeString, ast.TypeString, ast.TypeString, ast.TypeBool, ast.TypeString),
		spec("__std_http_request", ast.Type("Result[string,Error]"), ast.TypeString, ast.TypeString, ast.TypeString, ast.TypeInt, ast.TypeInt, ast.TypeString, ast.TypeString, ast.TypeString, ast.TypeBool, ast.TypeString),
		spec("__std_http_get_opts_resp", ast.Type("Result[HttpResponse,Error]"), ast.TypeString, ast.TypeInt, ast.TypeInt, ast.TypeString, ast.TypeString, ast.TypeBool, ast.TypeString),
		spec("__std_http_post_opts_resp", ast.Type("Result[HttpResponse,Error]"), ast.TypeString, ast.TypeString, ast.TypeInt, ast.TypeInt, ast.TypeString, ast.TypeString, ast.TypeString, ast.TypeBool, ast.TypeString),
		spec("__std_http_request_resp", ast.Type("Result[HttpResponse,Error]"), ast.TypeString, ast.TypeString, ast.TypeString, ast.TypeInt, ast.TypeInt, ast.TypeString, ast.TypeString, ast.TypeString, ast.TypeBool, ast.TypeString),
		spec("__std_http_serve_app", ast.Type("Result[bool,Error]"), ast.TypeString),
		spec("__std_sha256_hex", ast.TypeString, ast.TypeString),
		spec("__std_hmac_sha256_hex", ast.TypeString, ast.TypeString, ast.TypeString),
		spec("__std_random_hex", ast.Type("Result[string,Error]"), ast.TypeInt),
		spec("__std_jwt_sign_hs256", ast.Type("Result[string,Error]"), ast.TypeString, ast.TypeString, ast.TypeString),
		spec("__std_jwt_sign_hs256_prehdr", ast.Type("Result[string,Error]"), ast.TypeString, ast.TypeString, ast.TypeString),
		spec("__std_jwt_verify_hs256", ast.Type("Result[bool,Error]"), ast.TypeString, ast.TypeString),
		spec("__std_bcrypt_hash", ast.Type("Result[string,Error]"), ast.TypeString, ast.TypeInt),
		spec("__std_bcrypt_verify", ast.Type("Result[bool,Error]"), ast.TypeString, ast.TypeString),
		spec("__std_session_init", ast.Type("Result[bool,Error]"), ast.TypeString),
		spec("__std_session_put", ast.Type("Result[bool,Error]"), ast.TypeString, ast.TypeString, ast.TypeString, ast.TypeString),
		spec("__std_session_get_user", ast.Type("Result[string,Error]"), ast.TypeString, ast.TypeString),
		spec("__std_session_delete", ast.Type("Result[bool,Error]"), ast.TypeString, ast.TypeString),
		spec("__std_time_add_days", ast.Type("Result[string,Error]"), ast.TypeString, ast.TypeInt),
		spec("__std_kv_get", ast.TypeString, ast.TypeString, ast.TypeString),
		spec("__std_header_get", ast.TypeString, ast.TypeString, ast.TypeString),
		spec("__std_query_get", ast.TypeString, ast.TypeString, ast.TypeString),
		spec("__std_open_url", ast.Type("Result[bool,Error]"), ast.TypeString),
		spec("__std_args", ast.TypeString),
		spec("__std_getenv", ast.Type("Result[string,Error]"), ast.TypeString),
		spec("__std_cwd", ast.Type("Result[string,Error]")),
		spec("__std_chdir", ast.Type("Result[bool,Error]"), ast.TypeString),
		spec("__std_env_list", ast.Type("Result[string,Error]")),
		spec("__std_temp_dir", ast.Type("Result[string,Error]")),
		spec("__std_exe_path", ast.Type("Result[string,Error]")),
		spec("__std_home_dir", ast.Type("Result[string,Error]")),
		spec("__std_web_get_json", ast.Type("Result[string,Error]"), ast.TypeString),
		spec("__std_web_set_json", ast.Type("Result[bool,Error]"), ast.TypeString, ast.TypeString),
		spec("__std_base64_encode", ast.TypeString, ast.TypeString),
		spec("__std_base64_decode", ast.Type("Result[string,Error]"), ast.TypeString),
		spec("__std_path_basename", ast.TypeString, ast.TypeString),
		spec("__std_path_dirname", ast.TypeString, ast.TypeString),
		spec("__std_path_join", ast.TypeString, ast.TypeString, ast.TypeString),
		spec("__std_db_exec", ast.Type("Result[bool,Error]"), ast.TypeString, ast.TypeString),
		spec("__std_db_query", ast.Type("Result[string,Error]"), ast.TypeString, ast.TypeString),
		spec("__std_db_exec_with", ast.Type("Result[bool,Error]"), ast.TypeString, ast.TypeString, ast.TypeString),
		spec("__std_db_query_with", ast.Type("Result[string,Error]"), ast.TypeString, ast.TypeString, ast.TypeString),
		spec("__std_db_query_json", ast.Type("Result[string,Error]"), ast.TypeString, ast.TypeString),
		spec("__std_db_query_json_with", ast.Type("Result[string,Error]"), ast.TypeString, ast.TypeString, ast.TypeString),
		spec("__std_db_query_one_json", ast.Type("Result[string,Error]"), ast.TypeString, ast.TypeString),
		spec("__std_db_query_one_json_with", ast.Type("Result[string,Error]"), ast.TypeString, ast.TypeString, ast.TypeString),
		spec("__std_db_exec_returning_id", ast.Type("Result[int,Error]"), ast.TypeString, ast.TypeString),
		spec("__std_db_exec_returning_id_with", ast.Type("Result[int,Error]"), ast.TypeString, ast.TypeString, ast.TypeString),
		spec("__std_db_exec_params", ast.Type("Result[bool,Error]"), ast.TypeString, ast.TypeString, ast.TypeString),
		spec("__std_db_exec_params_with", ast.Type("Result[bool,Error]"), ast.TypeString, ast.TypeString, ast.TypeString, ast.TypeString),
		spec("__std_db_query_params", ast.Type("Result[string,Error]"), ast.TypeString, ast.TypeString, ast.TypeString),
		spec("__std_db_query_params_with", ast.Type("Result[string,Error]"), ast.TypeString, ast.TypeString, ast.TypeString, ast.TypeString),
		spec("__std_db_query_json_params", ast.Type("Result[string,Error]"), ast.TypeString, ast.TypeString, ast.TypeString),
		spec("__std_db_query_json_params_with", ast.Type("Result[string,Error]"), ast.TypeString, ast.TypeString, ast.TypeString, ast.TypeString),
		spec("__std_db_query_one_json_params", ast.Type("Result[string,Error]"), ast.TypeString, ast.TypeString, ast.TypeString),
		spec("__std_db_query_one_json_params_with", ast.Type("Result[string,Error]"), ast.TypeString, ast.TypeString, ast.TypeString, ast.TypeString),
		spec("__std_db_exec_returning_id_params", ast.Type("Result[int,Error]"), ast.TypeString, ast.TypeString, ast.TypeString),
		spec("__std_db_exec_returning_id_params_with", ast.Type("Result[int,Error]"), ast.TypeString, ast.TypeString, ast.TypeString, ast.TypeString),
		// Concurrency (std/sync)
		spec("__std_mutex_new", ast.TypeInt),
		spec("__std_mutex_lock", ast.TypeVoid, ast.TypeInt),
		spec("__std_mutex_unlock", ast.TypeVoid, ast.TypeInt),
		spec("__std_mutex_free", ast.TypeVoid, ast.TypeInt),
		spec("__std_chan_new", ast.TypeInt, ast.TypeInt),
		spec("__std_chan_send", ast.TypeBool, ast.TypeInt, ast.TypeString),
		spec("__std_chan_recv", ast.Type("Result[string,Error]"), ast.TypeInt),
		spec("__std_chan_close", ast.TypeVoid, ast.TypeInt),
		spec("__std_thread_spawn", ast.TypeInt, baztypes.Func(nil, ast.TypeVoid)),
		spec("__std_thread_join", ast.TypeBool, ast.TypeInt),
		spec("__std_executor_stats", ast.TypeString),
		// Raw TCP & UDP sockets (std/net)
		spec("__std_tcp_listen", ast.Type("Result[int,Error]"), ast.TypeString),
		spec("__std_tcp_local_addr", ast.Type("Result[string,Error]"), ast.TypeInt),
		spec("__std_tcp_accept", ast.Type("Result[int,Error]"), ast.TypeInt),
		spec("__std_tcp_connect", ast.Type("Result[int,Error]"), ast.TypeString),
		spec("__std_tcp_write", ast.Type("Result[int,Error]"), ast.TypeInt, ast.TypeString),
		spec("__std_tcp_write_gzip_http", ast.Type("Result[int,Error]"), ast.TypeInt, ast.TypeString, ast.TypeString),
		spec("__std_tcp_read", ast.Type("Result[string,Error]"), ast.TypeInt, ast.TypeInt),
		spec("__std_tcp_read_b64", ast.Type("Result[string,Error]"), ast.TypeInt, ast.TypeInt),
		spec("__std_tcp_poll_readable", ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_tcp_close", ast.TypeVoid, ast.TypeInt),
		spec("__std_udp_bind", ast.Type("Result[int,Error]"), ast.TypeString),
		spec("__std_udp_local_addr", ast.Type("Result[string,Error]"), ast.TypeInt),
		spec("__std_udp_send_to", ast.Type("Result[int,Error]"), ast.TypeInt, ast.TypeString, ast.TypeString),
		spec("__std_udp_recv_from", ast.Type("Result[string,Error]"), ast.TypeInt, ast.TypeInt),
		spec("__std_udp_close", ast.TypeVoid, ast.TypeInt),
		// Subprocess execution (std/process)
		spec("__std_proc_exec", ast.Type("Result[string,Error]"), ast.TypeString, ast.TypeString),
		// Regular expressions (std/regex)
		spec("__std_regex_match", ast.Type("Result[bool,Error]"), ast.TypeString, ast.TypeString),
		spec("__std_regex_find", ast.Type("Result[string,Error]"), ast.TypeString, ast.TypeString),
		spec("__std_regex_replace", ast.Type("Result[string,Error]"), ast.TypeString, ast.TypeString, ast.TypeString),
		// Compression (std/compress)
		spec("__std_gzip_compress_b64", ast.Type("Result[string,Error]"), ast.TypeString),
		spec("__std_gzip_decompress_b64", ast.Type("Result[string,Error]"), ast.TypeString),
		// Math (std/math)
		spec("__std_math_sqrt", ast.TypeFloat, ast.TypeFloat),
		spec("__std_math_pow", ast.TypeFloat, ast.TypeFloat, ast.TypeFloat),
		spec("__std_math_sin", ast.TypeFloat, ast.TypeFloat),
		spec("__std_math_cos", ast.TypeFloat, ast.TypeFloat),
		spec("__std_math_tan", ast.TypeFloat, ast.TypeFloat),
		spec("__std_math_log", ast.TypeFloat, ast.TypeFloat),
		spec("__std_math_exp", ast.TypeFloat, ast.TypeFloat),
		spec("__std_math_floor", ast.TypeFloat, ast.TypeFloat),
		spec("__std_math_ceil", ast.TypeFloat, ast.TypeFloat),
		spec("__std_math_round", ast.TypeFloat, ast.TypeFloat),
		spec("__std_math_abs_float", ast.TypeFloat, ast.TypeFloat),
		// WebSockets RFC 6455 (std/ws)
		spec("__std_ws_accept_key", ast.TypeString, ast.TypeString),
		spec("__std_ws_connect", ast.Type("Result[int,Error]"), ast.TypeString, ast.TypeString),
		spec("__std_ws_accept", ast.Type("Result[int,Error]"), ast.TypeInt),
		spec("__std_ws_upgrade_conn", ast.Type("Result[int,Error]"), ast.TypeInt, ast.TypeString),
		spec("__std_ws_send", ast.Type("Result[bool,Error]"), ast.TypeInt, ast.TypeString),
		spec("__std_ws_recv", ast.Type("Result[string,Error]"), ast.TypeInt),
		spec("__std_ws_close", ast.TypeVoid, ast.TypeInt),
		// Native Desktop GUI (std/gui — Win32 user32/gdi32/comctl32 + POSIX fallback)
		spec("__std_gui_window", ast.TypeInt, ast.TypeString, ast.TypeInt, ast.TypeInt),
		spec("__std_gui_show", ast.TypeBool, ast.TypeInt),
		spec("__std_gui_close", ast.TypeBool, ast.TypeInt),
		spec("__std_gui_set_title", ast.TypeBool, ast.TypeInt, ast.TypeString),
		spec("__std_gui_label", ast.TypeInt, ast.TypeInt, ast.TypeString, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_gui_button", ast.TypeInt, ast.TypeInt, ast.TypeString, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt, baztypes.Func(nil, ast.TypeVoid)),
		spec("__std_gui_input", ast.TypeInt, ast.TypeInt, ast.TypeString, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_gui_textarea", ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_gui_checkbox", ast.TypeInt, ast.TypeInt, ast.TypeString, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeBool),
		spec("__std_gui_listbox", ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_gui_listbox_add", ast.TypeBool, ast.TypeInt, ast.TypeString),
		spec("__std_gui_listbox_selected", ast.TypeString, ast.TypeInt),
		spec("__std_gui_progress", ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_gui_progress_set", ast.TypeBool, ast.TypeInt, ast.TypeInt),
		spec("__std_gui_get_text", ast.TypeString, ast.TypeInt),
		spec("__std_gui_set_text", ast.TypeBool, ast.TypeInt, ast.TypeString),
		spec("__std_gui_get_checked", ast.TypeBool, ast.TypeInt),
		spec("__std_gui_set_checked", ast.TypeBool, ast.TypeInt, ast.TypeBool),
		spec("__std_gui_canvas", ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_gui_canvas_clear", ast.TypeBool, ast.TypeInt, ast.TypeInt),
		spec("__std_gui_canvas_rect", ast.TypeBool, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_gui_canvas_circle", ast.TypeBool, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_gui_canvas_line", ast.TypeBool, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_gui_canvas_text", ast.TypeBool, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeString, ast.TypeInt),
		spec("__std_gui_message_box", ast.TypeBool, ast.TypeInt, ast.TypeString, ast.TypeString),
		spec("__std_gui_trigger_click", ast.TypeBool, ast.TypeInt),
		spec("__std_gui_poll_events", ast.TypeBool),
		spec("__std_gui_run", ast.TypeBool),
		spec("__std_gui_set_bounds", ast.TypeBool, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_gui_set_dark_mode", ast.TypeBool, ast.TypeInt, ast.TypeBool),
		spec("__std_gui_on_resize", ast.TypeBool, ast.TypeInt, baztypes.Func([]ast.Type{ast.TypeInt, ast.TypeInt}, ast.TypeVoid)),
		spec("__std_gui_trigger_resize", ast.TypeBool, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_gui_timer", ast.TypeInt, ast.TypeInt, ast.TypeInt, baztypes.Func(nil, ast.TypeVoid)),
		spec("__std_gui_trigger_timer", ast.TypeBool, ast.TypeInt),
		spec("__std_gui_open_file_dialog", ast.TypeString, ast.TypeInt, ast.TypeString, ast.TypeString),
		spec("__std_gui_save_file_dialog", ast.TypeString, ast.TypeInt, ast.TypeString, ast.TypeString),
		// String slicing & indexing helpers
		spec("__std_str_index_of", ast.TypeInt, ast.TypeString, ast.TypeString),
		spec("__std_str_slice", ast.TypeString, ast.TypeString, ast.TypeInt, ast.TypeInt),
		spec("__std_str_byte_len", ast.TypeInt, ast.TypeString),
		// Native PostgreSQL Wire-Protocol v3 client (std/pg)
		spec("__std_pg_connect", ast.Type("Result[int,Error]"), ast.TypeString, ast.TypeString, ast.TypeString, ast.TypeString),
		spec("__std_pg_query_json", ast.Type("Result[string,Error]"), ast.TypeInt, ast.TypeString),
		spec("__std_pg_close", ast.TypeVoid, ast.TypeInt),
		// Systems Memory, Fixed-Width C-ABI Packing & Volatile MMIO (std/mem)
		spec("__std_mem_alloc", ast.TypeInt, ast.TypeInt),
		spec("__std_mem_realloc", ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_mem_free", ast.TypeVoid, ast.TypeInt),
		spec("__std_mem_copy", ast.TypeVoid, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_mem_zero", ast.TypeVoid, ast.TypeInt, ast.TypeInt),
		spec("__std_mem_read_u8", ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_mem_write_u8", ast.TypeVoid, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_mem_read_u16", ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_mem_write_u16", ast.TypeVoid, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_mem_read_u32", ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_mem_write_u32", ast.TypeVoid, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_mem_read_i32", ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_mem_write_i32", ast.TypeVoid, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_mem_read_i64", ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_mem_write_i64", ast.TypeVoid, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_mem_read_f32", ast.TypeFloat, ast.TypeInt, ast.TypeInt),
		spec("__std_mem_write_f32", ast.TypeVoid, ast.TypeInt, ast.TypeInt, ast.TypeFloat),
		spec("__std_mem_read_f64", ast.TypeFloat, ast.TypeInt, ast.TypeInt),
		spec("__std_mem_write_f64", ast.TypeVoid, ast.TypeInt, ast.TypeInt, ast.TypeFloat),
		spec("__std_mem_read_volatile_u32", ast.TypeInt, ast.TypeInt),
		spec("__std_mem_write_volatile_u32", ast.TypeVoid, ast.TypeInt, ast.TypeInt),
		spec("__std_mem_cstr_from_string", ast.TypeInt, ast.TypeString),
		spec("__std_mem_string_from_cstr", ast.TypeString, ast.TypeInt),
		// Dynamic Plugin & Shared Library Loader (std/plugin)
		spec("__std_plugin_open", ast.TypeInt, ast.TypeString),
		spec("__std_plugin_sym", ast.TypeInt, ast.TypeInt, ast.TypeString),
		spec("__std_plugin_close", ast.TypeBool, ast.TypeInt),
		spec("__std_plugin_call_i64_0", ast.TypeInt, ast.TypeInt),
		spec("__std_plugin_call_i64_1", ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_plugin_call_i64_2", ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_plugin_call_i64_3", ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_plugin_call_f64_1", ast.TypeFloat, ast.TypeInt, ast.TypeFloat),
		spec("__std_plugin_call_str_1", ast.TypeInt, ast.TypeInt, ast.TypeString),
		spec("__std_plugin_last_error", ast.TypeString),
		// Hardware-Accelerated OpenGL 2D/3D GPU Graphics & Input Engine (std/gfx)
		spec("__std_gfx_init", ast.TypeInt, ast.TypeString, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_gfx_should_close", ast.TypeBool),
		spec("__std_gfx_poll", ast.TypeBool),
		spec("__std_gfx_begin_frame", ast.TypeVoid),
		spec("__std_gfx_end_frame", ast.TypeVoid),
		spec("__std_gfx_close", ast.TypeVoid),
		spec("__std_gfx_delta_time", ast.TypeFloat),
		spec("__std_gfx_fps", ast.TypeInt),
		spec("__std_gfx_time", ast.TypeFloat),
		spec("__std_gfx_width", ast.TypeInt),
		spec("__std_gfx_height", ast.TypeInt),
		spec("__std_gfx_clear", ast.TypeVoid, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_gfx_rect", ast.TypeVoid, ast.TypeFloat, ast.TypeFloat, ast.TypeFloat, ast.TypeFloat, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_gfx_rect_outline", ast.TypeVoid, ast.TypeFloat, ast.TypeFloat, ast.TypeFloat, ast.TypeFloat, ast.TypeFloat, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_gfx_circle", ast.TypeVoid, ast.TypeFloat, ast.TypeFloat, ast.TypeFloat, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_gfx_line", ast.TypeVoid, ast.TypeFloat, ast.TypeFloat, ast.TypeFloat, ast.TypeFloat, ast.TypeFloat, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_gfx_triangle", ast.TypeVoid, ast.TypeFloat, ast.TypeFloat, ast.TypeFloat, ast.TypeFloat, ast.TypeFloat, ast.TypeFloat, ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_gfx_text", ast.TypeVoid, ast.TypeFloat, ast.TypeFloat, ast.TypeString, ast.TypeFloat, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_gfx_texture_create", ast.TypeInt, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_gfx_texture_draw", ast.TypeVoid, ast.TypeInt, ast.TypeFloat, ast.TypeFloat, ast.TypeFloat, ast.TypeFloat),
		spec("__std_gfx_begin_3d", ast.TypeVoid, ast.TypeFloat, ast.TypeFloat, ast.TypeFloat, ast.TypeFloat, ast.TypeFloat, ast.TypeFloat, ast.TypeFloat),
		spec("__std_gfx_end_3d", ast.TypeVoid),
		spec("__std_gfx_cube_3d", ast.TypeVoid, ast.TypeFloat, ast.TypeFloat, ast.TypeFloat, ast.TypeFloat, ast.TypeFloat, ast.TypeFloat, ast.TypeFloat, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_gfx_grid_3d", ast.TypeVoid, ast.TypeInt, ast.TypeFloat),
		spec("__std_gfx_key_down", ast.TypeBool, ast.TypeInt),
		spec("__std_gfx_key_pressed", ast.TypeBool, ast.TypeInt),
		spec("__std_gfx_mouse_x", ast.TypeFloat),
		spec("__std_gfx_mouse_y", ast.TypeFloat),
		spec("__std_gfx_mouse_down", ast.TypeBool, ast.TypeInt),
		spec("__std_gfx_gamepad_connected", ast.TypeBool, ast.TypeInt),
		spec("__std_gfx_gamepad_axis", ast.TypeFloat, ast.TypeInt, ast.TypeInt),
		spec("__std_gfx_gamepad_button", ast.TypeBool, ast.TypeInt, ast.TypeInt),
		// Real-Time Native Audio & Synth Engine (std/audio)
		spec("__std_audio_init", ast.TypeBool, ast.TypeInt),
		spec("__std_audio_close", ast.TypeVoid),
		spec("__std_audio_play_tone", ast.TypeBool, ast.TypeFloat, ast.TypeInt, ast.TypeFloat, ast.TypeInt),
		spec("__std_audio_play_wav", ast.TypeBool, ast.TypeString, ast.TypeFloat),
		spec("__std_audio_play_pcm", ast.TypeBool, ast.TypeInt, ast.TypeInt, ast.TypeInt),
		// Hardware, Serial/UART & Bitwise Registers (std/hardware)
		spec("__std_serial_open", ast.TypeInt, ast.TypeString, ast.TypeInt),
		spec("__std_serial_write", ast.TypeInt, ast.TypeInt, ast.TypeString),
		spec("__std_serial_read", ast.TypeString, ast.TypeInt, ast.TypeInt),
		spec("__std_serial_close", ast.TypeBool, ast.TypeInt),
		spec("__std_hw_bit_set", ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_hw_bit_clear", ast.TypeInt, ast.TypeInt, ast.TypeInt),
		spec("__std_hw_bit_get", ast.TypeBool, ast.TypeInt, ast.TypeInt),
		spec("__std_hw_crc16", ast.TypeInt, ast.TypeString),
		spec("__std_hw_crc32", ast.TypeInt, ast.TypeString),
	}
	out := make([]FunctionSpec, 0, len(raw))
	for _, fn := range raw {
		spec := FunctionSpec{Name: fn.Name, Ret: substituteTypeAliases(fn.Ret, typeAliases)}
		if len(fn.Params) > 0 {
			spec.Params = make([]ast.Type, 0, len(fn.Params))
			for _, p := range fn.Params {
				spec.Params = append(spec.Params, substituteTypeAliases(p, typeAliases))
			}
		}
		out = append(out, spec)
	}
	return out
}

func spec(name string, ret ast.Type, params ...ast.Type) FunctionSpec {
	return FunctionSpec{Name: name, Params: params, Ret: ret}
}

func substituteTypeAliases(t ast.Type, aliases map[string]ast.Type) ast.Type {
	if len(aliases) == 0 || t == "" {
		return t
	}
	if replacement, ok := aliases[string(t)]; ok {
		return replacement
	}
	if !baztypes.IsGeneric(t) {
		return t
	}
	parsed := baztypes.MustParse(t)
	if len(parsed.Args) == 0 {
		if replacement, ok := aliases[parsed.Name]; ok {
			return replacement
		}
		return t
	}
	args := make([]baztypes.Type, 0, len(parsed.Args))
	changed := false
	for _, arg := range parsed.Args {
		next := substituteTypeAliases(baztypes.ToAST(arg), aliases)
		if next != baztypes.ToAST(arg) {
			changed = true
		}
		args = append(args, baztypes.MustParse(next))
	}
	if replacement, ok := aliases[parsed.Name]; ok {
		base := baztypes.MustParse(replacement)
		base.Args = args
		return baztypes.ToAST(base)
	}
	if !changed {
		return t
	}
	parsed.Args = args
	return baztypes.ToAST(parsed)
}
