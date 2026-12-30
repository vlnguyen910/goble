type CallErrorCause = { code: string; detail: string };

const messages: Record<string, string> = {
  conn_string_empty: "Dán connection string trước.",
  conn_string_invalid: "Connection string không hợp lệ. Kiểm tra lại định dạng URL.",
  unsupported_driver: "Chỉ hỗ trợ PostgreSQL, MySQL và SQLite.",
  invalid_port: "Port phải là số từ 1 đến 65535.",
  missing_host: "Nhập Host trước khi kết nối.",
  sqlite_path_invalid: "Chọn file database SQLite.",
  name_required: "Nhập tên trước khi lưu.",
  empty_script: "Nhập câu lệnh SQL trước khi chạy.",
  unsaved_connection: "Lưu kết nối trước khi lưu query.",
  read_only: "Kết nối đang chỉ đọc. Bấm “Cho phép sửa” để chỉnh sửa.",
  password_required: "Nhập Password để kết nối.",
  not_connected: "Chưa kết nối. Kết nối lại rồi thử lại.",
  no_transaction: "Không có transaction nào đang mở.",
  row_not_matched: "Dòng này đã bị sửa hoặc xoá ở nơi khác. Tải lại dữ liệu rồi thử lại.",
  no_primary_key: "Bảng không có primary key nên không sửa được dữ liệu.",
  unique_violation: "Giá trị bị trùng với một dòng đã có.",
  foreign_key_violation: "Giá trị tham chiếu tới dòng không tồn tại, hoặc dòng này đang được bảng khác tham chiếu.",
  not_null_violation: "Cột bắt buộc không được để NULL.",
  connection_not_found: "Không tìm thấy kết nối. Có thể nó đã bị xoá.",
  query_not_found: "Không tìm thấy query đã lưu. Có thể nó đã bị xoá.",
  table_not_found: "Không tìm thấy bảng. Tải lại schema rồi thử lại.",
  unknown_column: "Cột không tồn tại. Tải lại bảng rồi thử lại.",
  unreachable: "Không kết nối được tới server. Kiểm tra Host, Port và mạng.",
  timeout: "Database không phản hồi kịp. Thử lại sau.",
  auth_failed: "Sai User hoặc Password.",
  database_not_found: "Database không tồn tại. Kiểm tra lại tên database hoặc đường dẫn file.",
  permission_denied: "User không có quyền thực hiện thao tác này.",
};

function callCause(err: unknown): CallErrorCause | null {
  if (!(err instanceof Error)) return null;
  const cause = err.cause as Partial<CallErrorCause> | undefined;
  if (typeof cause?.code !== "string") return null;
  return { code: cause.code, detail: cause.detail ?? err.message };
}

export function errorMessage(err: unknown): string {
  const cause = callCause(err);
  if (cause) return messages[cause.code] ?? `Có lỗi không mong muốn: ${cause.detail}`;
  if (err instanceof Error) return err.message;
  return String(err);
}
