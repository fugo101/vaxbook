/** Where a guest's data is and how it can get lost (spec F01.2). It cannot be closed. */
export function StorageNotice() {
  return (
    <p className="mt-10 rounded-xl border-l-4 border-primary bg-secondary px-4 py-3 text-base leading-relaxed">
      Dữ liệu chỉ lưu trên thiết bị này, có thể mất nếu xoá dữ liệu trình duyệt. Trình duyệt có thể
      tự xoá nếu lâu không mở hoặc khi dùng chế độ ẩn danh; người khác dùng chung thiết bị có thể
      xem được.
    </p>
  );
}
