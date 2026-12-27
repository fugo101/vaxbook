# VaxBook — Đặc tả tính năng MVP

> **Bản tiếng Việt để tham khảo.** Bản gốc là [`feature-spec-mvp.md`](feature-spec-mvp.md) (tiếng Anh); khi hai bản lệch nhau, bản tiếng Anh có hiệu lực. Chuỗi giao diện (UI) tiếng Việt trong bản gốc được giữ nguyên văn.

| | |
|---|---|
| **Phiên bản** | 1.22 |
| **Ngày** | 2026-12-26 |
| **Trạng thái** | Đã chốt bước tính năng (2 vòng rà soát, Phụ lục A). v1.1: chỉnh theo SAD (xem Phụ lục B). v1.2: chốt ngữ nghĩa bộ máy gợi ý (Phụ lục C). v1.3: các điểm làm rõ bộ máy gợi ý và các issue sau S8 #53, #56, #62, #63, #64 (Phụ lục D). v1.4: các bản sửa bộ máy gợi ý #46 và #61 (Phụ lục E). v1.5: các bản sửa bộ máy gợi ý và xác nhận hồ sơ người lớn (Phụ lục F), cách tính tuổi người lớn ở F03.5 và chốt số quyết định (#115). v1.6 bổ sung khai báo theo bệnh và tình trạng mang thai vào API tài khoản (Phụ lục G, #120). v1.7: khoảng nhìn lại vaccine sống không còn bị rút ngắn khi bật cờ mang thai muộn (Phụ lục H, #117). v1.8: nội dung của tệp "Tải dữ liệu của tôi" (Phụ lục I, #131). v1.9: trang chủ, giao diện sáng và trình duyệt tối thiểu (Phụ lục J, #134). v1.10: hồ sơ khách trên thiết bị (Phụ lục K, #144). v1.11: lịch sử tiêm của khách trên thiết bị (Phụ lục L, #145). v1.12: khách ghi việc đang mang thai hoặc dự định mang thai (Phụ lục M, #148). v1.13: các câu chữ của một gợi ý (F05.13, Phụ lục N, #149). v1.14: miễn trừ trách nhiệm và trang gợi ý cho khách (F05.14, Phụ lục O, #150). v1.15: khách ghi nhận về một bệnh điều không phải là mũi tiêm (F04.6, Phụ lục P, #155). v1.16: người lớn trả lời "Bạn đã từng tiêm chưa?" cho một bệnh bằng một lần chạm (F03.6, Phụ lục Q, #156). v1.17: lần lưu cảnh báo khi khoảng cách, độ tuổi hoặc số thứ tự của một mũi có vẻ sai, và có thể tự đưa hồ sơ ra khỏi "Chưa nhập xong" (F03.6, F04.4, Phụ lục R, #157). v1.18: ghi chú về vaccine sống áp dụng cả khi chưa xác định được sản phẩm dùng cho bệnh đó (F05.7, Phụ lục S, #162). v1.19: khách có thể chọn vaccine trong danh mục khi ghi mũi tiêm (F04.1, Phụ lục T, #163). v1.20: biểu mẫu mũi tiêm và lời xác nhận sau khi lưu thông báo khi có bệnh chỉ thông tin (F04.1, F04.4, Phụ lục U, #164). v1.21 bổ sung cách tải tệp dữ liệu cho khách và nút "Tải về trước" trong hộp thoại xoá (F01.2, F01.4, F01.7, Phụ lục V, #171). v1.22 cho khách mở tệp dữ liệu trên thiết bị (F01.4, F01.7, F02, F03.2, Phụ lục W, #172) |
| **Tài liệu liên quan** | [`docs/research/2026-11-10-feature-research.md`](research/2026-11-10-feature-research.md), [`docs/sad.md`](sad.md), [`GLOSSARY.md`](../GLOSSARY.md) |

> Tài liệu này chỉ mô tả **tính năng** (làm gì, quy tắc nghiệp vụ, phạm vi). Kiến trúc, công nghệ, hạ tầng thuộc SAD.
> Các mục ghi **(CHƯA KIỂM CHỨNG)** dựa trên nghiên cứu chưa được xác nhận từ nguồn gốc.

---

## 1. Tổng quan

### 1.1 Mục tiêu
VaxBook là web app giúp người dùng tại Việt Nam:
1. Lưu lịch sử tiêm chủng của bản thân và người thân.
2. Biết **hiện tại nên cân nhắc tiêm gì**, dựa trên tuổi, giới tính, lịch sử đã tiêm và bảng lịch tiêm theo độ tuổi.
3. Tra cứu danh mục bệnh, các dòng vaccine của từng bệnh và bảng tiêm theo độ tuổi.

### 1.2 Định vị
- **Phi lợi nhuận**, công cụ hỗ trợ cá nhân, do một cá nhân vận hành.
- Thông tin **chỉ mang tính tham khảo, gợi ý**. Quyết định tiêm thuộc về người dùng sau khi tham khảo ý kiến bác sĩ.
- Cố gắng xây dữ liệu chính xác nhất có thể, nhưng **không thay thế bác sĩ** và **không phải nguồn dữ liệu chuẩn**.
- Mức trách nhiệm có thể được nâng lên trong tương lai nếu có tổ chức đứng ra bảo trợ.

### 1.3 Người dùng mục tiêu
| Persona | Mô tả | Nhu cầu chính |
|---|---|---|
| **Cá nhân** | Người trung niên độc thân, chỉ dùng cho bản thân, thường không nhớ lịch sử tiêm thời nhỏ | Biết mình nên tiêm gì ở tuổi hiện tại, nhắc mũi nhắc định kỳ |
| **Bố mẹ** | Theo dõi lịch tiêm cho con nhỏ (0–6 tuổi là giai đoạn dày mũi nhất) | Không bỏ lỡ mốc, biết mũi nào miễn phí (TCMR) |
| **Người chăm sóc** | Theo dõi cho bố mẹ già, có thể không theo dõi cho chính mình | Gợi ý cho người cao tuổi (cúm, phế cầu, zona…) |

### 1.4 Khác biệt so với giải pháp hiện có
Các giải pháp hiện có (VNeID, hệ thống tiêm chủng quốc gia, app VNVC, app Long Châu, các app cũ ngừng cập nhật) xem chi tiết tại tài liệu nghiên cứu. VaxBook khác ở:
1. Sổ tiêm **trung lập**, gom mũi tiêm từ mọi nơi (TCMR, VNVC, Long Châu, nước ngoài, sổ giấy).
2. Gợi ý **có trích nguồn**, không gắn với việc bán hàng.
3. Xử lý được trường hợp **không nhớ ngày tiêm, không nhớ tên vaccine, không nhớ lịch sử thời nhỏ**.
4. Phủ cả người lớn, người cao tuổi, phụ nữ mang thai / dự định mang thai.

---

## 2. Nguyên tắc sản phẩm

| # | Nguyên tắc | Áp dụng |
|---|---|---|
| P1 | **An toàn khi không chắc chắn** | Khi dữ liệu không đầy đủ, không bao giờ gợi ý tiêm *sớm hơn* mức an toàn, và không gợi ý mũi có thể đã *quá tuổi tối đa*; đưa vào nhóm "Chưa rõ" thay vì đoán |
| P2 | **Luôn trích nguồn** | Mỗi gợi ý / quy tắc có nguồn và ngày cập nhật bộ quy tắc |
| P3 | **Tham khảo, không chỉ định** | Văn phong "có thể cân nhắc", luôn kèm "hỏi bác sĩ" |
| P4 | **Thu thập tối thiểu** | Chỉ thu những gì cần; mọi trường nhân khẩu đều có thể bỏ trống |
| P5 | **Không làm user nản** | Không dội hàng loạt cảnh báo đỏ; gom mục chưa rõ vào một nhóm |
| P6 | **Thiết kế cho mở rộng** | Các tính năng hoãn (giá, push, chia sẻ, chuyển hồ sơ…) phải bổ sung được mà không phải migrate lớn |

---

## 3. Phạm vi

### 3.1 CÓ trong MVP

| Mã | Nhóm | Tính năng |
|---|---|---|
| F01 | Truy cập | Đăng nhập email OTP; chế độ khách; chuyển dữ liệu khách sang tài khoản; xoá; rút đồng ý; đổi email; tải dữ liệu của tôi |
| F02 | Bắt đầu sử dụng | Chọn đối tượng theo dõi; chấp nhận miễn trừ trách nhiệm; đồng ý xử lý dữ liệu |
| F03 | Hồ sơ | Nhiều hồ sơ / tài khoản; hồ sơ "Tôi" tuỳ chọn; giao diện tự suy ra cá nhân / gia đình; xác nhận đồng ý cho hồ sơ người lớn khác; tình trạng lịch sử khi tạo hồ sơ |
| F04 | Lịch sử tiêm | Nhập theo bệnh, sản phẩm tuỳ chọn, mũi phối hợp, độ chính xác ngày, "không nhớ thời nhỏ", kiểm tra dữ liệu nhập, ghi nhận theo bệnh sau khi hỏi bác sĩ |
| F05 | Bộ máy gợi ý | Gợi ý theo tuổi, giới, lịch sử, khoảng cách mũi, tiêm bù, phác đồ sản phẩm, nhắc định kỳ, mang thai |
| F06 | Bảng theo độ tuổi | Bản công khai + bản cá nhân hoá; dạng danh sách trên mobile |
| F07 | Danh mục | Bệnh, sản phẩm (không giá), link sang VNVC / Long Châu |
| F08 | Thông báo | Trung tâm thông báo trong app; email nhắc lịch gộp theo tài khoản; cài đặt kênh |
| F09 | Bản in | Trang in lịch sử tiêm của một hồ sơ |
| F10 | Minh bạch dữ liệu | Miễn trừ trách nhiệm 4 tầng; trang "Về dữ liệu"; nút "Báo sai dữ liệu" |
| F11 | Admin | Quản lý danh mục & quy tắc qua changeset; diff, duyệt, xuất bản, rollback; tạm ngưng tính lịch khẩn cấp; hàng chờ báo lỗi |
| F12 | MCP admin | Thêm / sửa / xoá dữ liệu dưới dạng changeset; chạy thử bộ máy gợi ý |
| F13 | AI rà soát | 5 vai trò chuyên môn; chặn xuất bản khi có lỗi mức cao |

Nền tảng: web **mobile-first**, **chỉ tiếng Việt**, PWA cơ bản (cài lên màn hình chính). Web app, khu vực admin và, trong phạm vi áp dụng được, email đặt mục tiêu **WCAG 2.2 mức AA** ([`ACCESSIBILITY.md`](../ACCESSIBILITY.md)); màu sắc không bao giờ là tín hiệu duy nhất, nên mọi nhóm luôn giữ nhãn chữ ở mọi nơi hiển thị, kể cả email và trang in.

Giao diện và trình duyệt:
- MVP **chỉ có giao diện sáng**. Màu chính là xanh mòng két trên nền trắng, tránh đỏ, cam, vàng và xanh lá của các nhóm gợi ý. Chữ to, rõ, dùng phông Be Vietnam Pro do chính app phục vụ.
- **Trình duyệt tối thiểu:** Safari và iOS 16.4, Chrome và Edge 111, Firefox 128. Trình duyệt cũ hơn thấy "Trình duyệt này quá cũ. Hãy cập nhật hoặc dùng máy khác." thay vì trang trắng.
- Trang mở khi không có JavaScript báo rằng cần bật: "VaxBook cần JavaScript để chạy. Hãy bật JavaScript trong trình duyệt rồi tải lại trang."
- Địa chỉ không tồn tại hiện "Không tìm thấy trang", "Địa chỉ này không có trên VaxBook. Hãy kiểm tra lại đường dẫn hoặc về trang chủ." và liên kết "Về trang chủ".

### 3.2 KHÔNG làm trong MVP
Các mục có trong §6 được thiết kế sẵn để bổ sung dễ; các mục còn lại (bản đồ trung tâm, tình trạng còn hàng, gói tiêm, app native) chưa có thiết kế sẵn.
- Giá theo nguồn & đồng bộ giá (VNVC, Long Châu, …)
- Web push
- Chia sẻ một hồ sơ cho nhiều tài khoản cùng quản lý
- **Tách một hồ sơ thành tài khoản riêng / chuyển hồ sơ sang tài khoản khác**
- Đăng nhập Google
- Ảnh sổ tiêm, OCR
- Đồng bộ từ VNeID / hệ thống tiêm chủng quốc gia
- Gợi ý theo bệnh nền, du lịch, nghề nghiệp
- Đặt lịch tiêm, bản đồ trung tâm, tình trạng còn hàng, gói tiêm
- Tiếng Anh, app native

---

## 4. Đặc tả chi tiết

### F01 — Truy cập & tài khoản

**F01.1 Đăng nhập email OTP**
- Tài khoản chỉ định danh bằng **email**. Không thu số điện thoại, họ tên thật, CCCD, địa chỉ.
- Đăng nhập không mật khẩu bằng mã OTP gửi qua email.
- Đăng xuất xoá mọi dữ liệu hồ sơ và lịch sử của tài khoản đang lưu tạm trên thiết bị.

**F01.2 Chế độ khách**
- Khách dùng được: tạo hồ sơ tạm, nhập lịch sử, xem gợi ý, bảng theo độ tuổi, danh mục.
- Dữ liệu khách **chỉ lưu trên trình duyệt**; khách không nhận email nhắc lịch và không có trung tâm thông báo (chỉ banner).
- Hiển thị rõ: "Dữ liệu chỉ lưu trên thiết bị này, có thể mất nếu xoá dữ liệu trình duyệt. Trình duyệt có thể tự xoá nếu lâu không mở hoặc khi dùng chế độ ẩn danh; người khác dùng chung thiết bị có thể xem được."
- Cài đặt của khách luôn có nút **"Xoá toàn bộ dữ liệu trên thiết bị này"** (có xác nhận).
- Thông báo trên luôn hiện ở bước 1 (F02) và ở danh sách hồ sơ (F03.4), không có nút đóng.
- Khi app chưa có trang cài đặt, nút xoá toàn bộ nằm ở danh sách hồ sơ. Khi có ít nhất một hồ sơ, nút "Tải dữ liệu của tôi" nằm dưới thông báo lưu trữ và trên nút xoá toàn bộ. Hộp xác nhận hỏi "Xoá toàn bộ dữ liệu trên thiết bị này?" và ghi "Mọi hồ sơ và lịch sử tiêm trên thiết bị này sẽ bị xoá và không khôi phục được." Nút xác nhận xoá là "Xoá toàn bộ" và nút huỷ là "Huỷ". Xoá xong, trên thiết bị không còn gì, trang chủ mở ra và báo "Đã xoá toàn bộ dữ liệu trên thiết bị này." Nút này cũng xoá việc đã tick miễn trừ (F02.2), nên người dùng tiếp theo phải tick lại.
- App chỉ báo đã lưu hoặc đã xoá khi việc đó thực sự xong. Khi không ghi hoặc không đọc được dữ liệu trên thiết bị:
  - Lưu không được thì nội dung đã nhập vẫn còn: "Chưa lưu được. Nội dung bạn nhập vẫn còn trên trang này. Hãy thử lại." Xoá không được thì hộp xác nhận báo "Chưa xoá được. Hãy thử lại."
  - Đọc không được thì hiện trang "Không đọc được dữ liệu trên thiết bị này" với nút "Thử lại". Trang chủ vẫn mở được.
  - Khi một thẻ đang chạy bản VaxBook cũ không nhả dữ liệu, bản mới hơn không cập nhật được cách lưu. Mọi trang đọc dữ liệu khi đó ghi "VaxBook đang mở ở một thẻ khác với bản cũ. Hãy đóng các thẻ VaxBook khác rồi thử lại.", kèm "Thử lại", thay vì để trang trống. Biểu mẫu không lưu được vì lý do này đặt "Chưa lưu được." trước câu đó và giữ nội dung đã nhập, còn hộp thoại xoá đặt "Chưa xoá được." trước câu đó. Trang chủ vẫn mở được.
  - Khi một bản VaxBook mới hơn đã mở dữ liệu ở thẻ (tab) khác: "VaxBook đã có bản mới. Hãy tải lại trang để tiếp tục." Biểu mẫu ghi thêm "Chưa lưu được." ở trước, hoặc "Chưa xoá được." trong hộp xoá; biểu mẫu hồ sơ, mũi tiêm, mang thai và ghi nhận về một bệnh còn ghi "Nội dung bạn nhập trên trang này sẽ mất khi tải lại." Trang không đọc được dữ liệu có nút "Tải lại trang". App không bao giờ tự tải lại, nên nội dung đã nhập vẫn còn trên trang cho đến khi người dùng tải lại.
- Không trang nào tự thay đổi vì một thẻ khác: trang mở tiếp theo sẽ thấy thay đổi đó. Ngoại lệ duy nhất là trang gợi ý (F05.14): trang đọc lại thiết bị khi được hiện lại; ở đó không có gì để nhập nên không mất gì (F05.9).

**F01.3 Chuyển dữ liệu khách sang tài khoản**
Khi khách đăng ký / đăng nhập mà trình duyệt còn dữ liệu khách:
1. Liệt kê từng hồ sơ khách (biệt danh, số mũi) có ô chọn, mặc định chọn hết.
2. Nếu tài khoản chưa có đồng ý "Lưu dữ liệu tiêm chủng" → hiện màn đồng ý (F02.3) **trước khi** tải lên; không đồng ý thì không tải gì.
3. Nếu tài khoản đã có hồ sơ "Tôi" và dữ liệu khách cũng có "Tôi" → hỏi "Hồ sơ nào là bạn?"; hồ sơ còn lại thành hồ sơ người thân (giữ biệt danh). Đảm bảo F03.2 (tối đa một "Tôi").
4. Không tự gộp các hồ sơ trùng biệt danh.
5. Hiện tóm tắt "Đã chuyển N hồ sơ, M mũi tiêm" rồi mới xoá bản trên trình duyệt.
- Việc chuyển là **tất cả hoặc không** cho các hồ sơ đã chọn; chạy lại không tạo bản trùng.
- Xác nhận miễn trừ trách nhiệm đã tick lúc là khách được giữ (nếu cùng phiên bản).
- Với mỗi hồ sơ được chọn **không phải "Tôi"** của người từ 18 tuổi hoặc chưa rõ tuổi (kể cả hồ sơ "Tôi" vừa chuyển thành người thân ở bước 3): hiện ô tick F03.5 cho từng hồ sơ trước khi tải lên và ghi bản ghi đồng ý (tài khoản, hồ sơ). Hồ sơ không được tick thì bị bỏ chọn và vẫn để trên thiết bị.
- Từ chối chuyển → khi đang đăng nhập không hiển thị dữ liệu khách; Cài đặt có mục "Dữ liệu khách trên thiết bị này" với nút "Chuyển vào tài khoản" và "Xoá". Quy tắc ẩn này chỉ áp dụng cho tài khoản **đang có** đồng ý "Lưu dữ liệu tiêm chủng" (xem F01.5).

**F01.4 Xoá dữ liệu**
- Xoá **từng hồ sơ**: xoá toàn bộ lịch sử tiêm và trạng thái của hồ sơ; huỷ ngay mọi email nhắc chưa gửi liên quan tới hồ sơ; xoá các thông báo của hồ sơ. Email gộp kế tiếp được tạo lại từ dữ liệu còn lại.
- Xoá **toàn bộ tài khoản**: như trên cho mọi hồ sơ mà tài khoản là chủ sở hữu duy nhất (MVP: mọi hồ sơ), cộng email, mọi thông báo, email chờ gửi, bản ghi đồng ý.
- Dữ liệu người dùng là **xoá cứng**; xoá mềm (F11.3) chỉ áp dụng cho danh mục và quy tắc.
- Nhật ký hệ thống chỉ lưu mã định danh nội bộ, không lưu email hay biệt danh.
- **Giai đoạn beta không có bản sao lưu** (SAD, ADR-0007): dữ liệu đã xoá mất ngay; đổi lại, sự cố máy chủ có thể làm mất dữ liệu. Trang "Về dữ liệu" nói rõ điều này và khuyên dùng "Tải dữ liệu của tôi" (F01.7) định kỳ. Khi có sao lưu (điều kiện trước public), trang này ghi thời hạn dữ liệu đã xoá còn tồn tại trong bản sao lưu.
- Cả hai thao tác yêu cầu xác nhận lại; sau khi xoá không khôi phục được. Hộp thoại xác nhận có nút **"Tải về trước"** (F01.7).
- Với khách, hộp xác nhận xoá một hồ sơ hỏi "Xoá hồ sơ “Bé Na”?" và ghi "Toàn bộ lịch sử tiêm của hồ sơ này sẽ bị xoá và không khôi phục được." Nút xác nhận xoá là "Xoá hồ sơ" và nút huỷ là "Huỷ". Xoá xong: "Đã xoá hồ sơ “Bé Na”." Ở mọi hộp xoá của khách, bấm "Huỷ" hoặc phím Esc thì không có gì thay đổi. Bấm đúp vào nút mở hộp thì không tính là đã xác nhận. Bấm đúp ở trang trước, ví dụ trên "Lưu", thì lần bấm thứ hai không mở hộp này. Hồ sơ đã xoá không sống lại khi người dùng lưu một biểu mẫu còn đang mở của hồ sơ đó: biểu mẫu vẫn còn và báo "Chưa lưu được vì hồ sơ này đã bị xoá."
- Hộp thoại xoá một hồ sơ của khách có nút "Tải về trước" giữa "Huỷ" và "Xoá hồ sơ". Hộp thoại xoá toàn bộ có nút này ở cùng vị trí khi có ít nhất một hồ sơ. Người dùng có thể tải tệp hoặc bỏ qua. Tải tệp xong, hộp thoại vẫn mở (F01.7). App đã có thể mở lại tệp thành dữ liệu khách (F01.7). Vẫn cần kiểm tra trên điện thoại thật (#6) trước khi đưa web cho khách đến người dùng thật.

**F01.5 Rút đồng ý "Lưu dữ liệu tiêm chủng"**
- Rút đồng ý → xoá toàn bộ hồ sơ và lịch sử tiêm trên server (như F01.4), **giữ tài khoản** (chỉ còn email và cài đặt).
- Trước khi rút, user được chọn **giữ một bản trên thiết bị** dưới dạng dữ liệu khách (F01.2); hộp thoại có nút "Tải về trước" (F01.7).
- Sau khi rút đồng ý (hoặc khi chưa tick đồng ý lưu theo F02.3), user **vẫn đăng nhập nhưng dùng như chế độ khách**: dữ liệu khách trên thiết bị, kể cả bản vừa giữ lại, được hiển thị và dùng như F01.2. Đăng xuất **không** xoá bản này.
- Muốn lưu lại trên tài khoản thì phải đồng ý lại → chạy luồng chuyển F01.3.
- Cài đặt có mục **"Quyền riêng tư"** liệt kê từng đồng ý (lưu dữ liệu, email nhắc lịch, đồng ý theo từng hồ sơ người thân — F03.5) kèm ngày đồng ý, và cho rút từng mục. Mỗi lần đồng ý / rút đều ghi bản ghi đồng ý có phiên bản văn bản.
- Rút đồng ý theo **một hồ sơ** (F03.5) → xoá hồ sơ đó trên server như xoá từng hồ sơ (F01.4); hộp thoại có nút "Tải về trước" (F01.7).

**F01.6 Đổi email**
- Khi đang đăng nhập: nhập email mới → xác nhận bằng OTP gửi tới email mới → gửi thông báo trung tính tới email cũ.
- Người vận hành **không khôi phục tài khoản thủ công** (khó xác minh danh tính, dễ bị giả danh để lấy dữ liệu sức khoẻ). Ghi rõ điều này ở trang "Về dữ liệu" và trong Cài đặt.

**F01.7 Tải dữ liệu của tôi**
- Xuất toàn bộ hồ sơ và lịch sử tiêm ra một **tệp có cấu trúc**; dùng được cho cả khách. Tệp dành cho VaxBook đọc lại (bệnh và vaccine ghi bằng mã định danh, không ghi tên; bản để đọc là F09) và giữ đủ những gì cần để dựng lại hồ sơ: mở tệp sẽ thành dữ liệu khách (F01.2), rồi F01.3 chuyển vào tài khoản. Tệp không chứa email, bản ghi đồng ý, cài đặt nhắc lịch hay xác nhận miễn trừ trách nhiệm, nên đưa cho người khác được, và người mở tệp không vì thế mà đã đồng ý hay xác nhận gì. Ở bước 1 (F02) và danh sách hồ sơ, kể cả khi danh sách trống, liên kết "Mở tệp dữ liệu" dẫn đến trang cùng tên. Trang ghi "Các hồ sơ trong tệp sẽ được thêm vào thiết bị này. Hồ sơ đã có trên thiết bị được giữ nguyên." Chọn "Tệp đã tải về từ VaxBook" rồi bấm "Mở tệp". Nút "Huỷ" trở về danh sách hồ sơ. Nếu chưa chọn tệp, trang báo "Hãy chọn tệp." Tệp trên 20 MB, tệp không đọc được, phiên bản không được hỗ trợ, hoặc tệp có cấu trúc hay giá trị không hợp lệ, mã trùng hoặc bản ghi mâu thuẫn đều bị từ chối toàn bộ và trang báo "Không đọc được tệp này. Hãy chọn tệp đã tải về từ VaxBook. Nếu đã chọn đúng tệp, hãy tải lại trang rồi thử lại." App chỉ thêm hồ sơ có mã chưa có trên thiết bị, trong cùng một giao dịch. Bản trên thiết bị được giữ nguyên dù tệp cũ hay mới hơn. Trên danh sách, app báo "Đã thêm 2 hồ sơ, 5 mũi tiêm." hoặc "Không có hồ sơ nào được thêm." Các bản giống nhau được liệt kê như "Đã có sẵn trên thiết bị: “Mẹ”." Nếu hồ sơ "Tôi" trong tệp trở thành hồ sơ người thân (F03.2), app báo "Đã thêm “Tôi” như người thân. Nếu cần, hãy sửa biệt danh để khỏi nhầm." Mỗi bản khác nhau có một dòng riêng, chẳng hạn "Giữ nguyên “Bé Na” trên thiết bị (5 mũi tiêm), khác với bản trong tệp tạo ngày 27/12/2026 (7 mũi tiêm)." Sau các dòng này, app nhắc một lần "Muốn dùng bản trong tệp, hãy xoá hồ sơ đó trên thiết bị rồi mở lại tệp."
- Nút "Tải về trước" xuất hiện trong hộp thoại xoá hồ sơ, xoá tài khoản và rút đồng ý. Nút này luôn tải đúng tệp đó với mọi hồ sơ, kể cả khi chỉ xoá một hồ sơ; muốn chia sẻ lịch sử của một người thì dùng bản in (F09). Với khách, nút "Tải dữ liệu của tôi" ở danh sách hồ sơ và nút "Tải về trước" trong hộp thoại xoá (F01.4) cùng tạo một tệp từ dữ liệu trên thiết bị. Việc tải tệp không thay đổi dữ liệu của khách và giữ nguyên trang đang mở cùng dữ liệu đã đọc cho trang đó. Ví dụ, khi tạo tệp ngày 27/12/2026, app báo "Đã tạo tệp vaxbook-2026-12-27.json. Hãy kiểm tra xem tệp đã được lưu chưa." Trình duyệt không cho trang biết tệp đã được lưu hay chưa. Khi không đọc được dữ liệu, app báo "Chưa tạo được tệp. Hãy thử lại." Nếu một thẻ đang chạy bản cũ giữ dữ liệu hoặc bản mới hơn đã mở dữ liệu, app đặt "Chưa tạo được tệp." trước câu tương ứng ở F01.2.

### F02 — Bắt đầu sử dụng (onboarding)

**Trang chủ.** Hiện tên VaxBook, "Lưu lịch sử tiêm chủng của bạn và người thân, và xem nên cân nhắc tiêm gì tiếp theo." và "Thông tin chỉ để tham khảo, không thay thế tư vấn của bác sĩ." Nút "Bắt đầu" dẫn tới bước 1, hoặc tới danh sách hồ sơ (F03.4) khi thiết bị đã có hồ sơ. Trang chủ vẫn mở được khi không đọc được dữ liệu trên thiết bị.

1. **"Bạn muốn theo dõi lịch tiêm cho ai?"** — chọn nhiều: `Bản thân` / `Người thân (con, bố mẹ…)`.
   - Lựa chọn chỉ quyết định **bước tạo hồ sơ tiếp theo**, không tạo ra "chế độ" nào (xem F03.4).
   - Phải chọn ít nhất một mục; không chọn gì thì hiện "Hãy chọn ít nhất một mục." và vẫn ở bước này. Nút là "Tiếp tục".
   - Chọn cả hai → biểu mẫu hồ sơ "Tôi", rồi biểu mẫu người thân. Chọn một mục → chỉ biểu mẫu đó. Khi đã có hồ sơ "Tôi" thì bỏ qua biểu mẫu "Tôi".
   - Câu trả lời không được lưu lại. Có thể dùng liên kết "Mở tệp dữ liệu" dưới biểu mẫu để mở tệp (F01.7).
2. **Miễn trừ trách nhiệm** — bắt buộc tick *"Tôi hiểu thông tin chỉ để tham khảo, không thay thế tư vấn của bác sĩ"* trước khi xem gợi ý cá nhân. Áp dụng cả với khách.
   - Bảng theo độ tuổi bản công khai (F06) và danh mục (F07) **không cần tick**; bản cá nhân hoá F06 và các gợi ý chỉ hiển thị sau khi đã tick.
   - Văn bản miễn trừ có **số phiên bản**; khi phiên bản đổi, user (kể cả khách) phải tick lại trước khi xem gợi ý.
   - Chỉ cần tick trước khi xem gợi ý cá nhân, không cần trước khi tạo hồ sơ: có thể nhập hồ sơ (F03) và lịch sử tiêm (F04) trước khi tick.
   - Trang gợi ý (F05.14) hiện miễn trừ thay cho gợi ý cho đến khi phiên bản hiện hành được chấp nhận. Miễn trừ không có địa chỉ riêng, và hồ sơ, mũi tiêm cùng trang của một bệnh (F04.6) vẫn mở được khi chưa tick.
   - Tiêu đề là "Trước khi xem gợi ý". Có ô chưa tick sẵn, ghi câu ở trên, và nút "Xem gợi ý".
   - Bấm tiếp khi chưa tick thì hiện "Hãy đánh dấu ô này để xem gợi ý." ở ô đó. Không lưu được việc tick thì báo như với một nút lưu (F01.2), "Chưa lưu được. Hãy thử lại.", và không hiện gợi ý.
   - Với khách, một lần tick áp dụng cho cả thiết bị, không riêng hồ sơ nào: thiết bị giữ phiên bản đã chấp nhận cho đến khi "Xoá toàn bộ" (F01.2) xoá nó.
   - Cảnh báo sau khi lưu (F04.4) và việc tự động thoát khỏi "Chưa nhập xong" (F03.6) cũng cần tick, vì cảnh báo là tư vấn cá nhân. Lưu trước khi tick thì không có cả hai, và về sau cũng không có.
3. **Đồng ý xử lý dữ liệu** (chỉ khi có tài khoản) — tách riêng từng mục, không tick sẵn:
   - Lưu dữ liệu tiêm chủng (bắt buộc để lưu trên tài khoản). Văn bản nói rõ **đây là thông tin sức khoẻ (dữ liệu nhạy cảm)**, và với hồ sơ trẻ em: *"Tôi là cha mẹ / người giám hộ của trẻ em mà tôi tạo hồ sơ"*.
   - Nhận email nhắc lịch (tuỳ chọn).
   - **Không tick** "Lưu dữ liệu tiêm chủng" → tiếp tục dùng ở **chế độ khách** (F01.2). Rút đồng ý về sau: xem F01.5.
4. Tạo hồ sơ đầu tiên (F03), gồm câu hỏi tình trạng lịch sử tiêm (F03.6).

### F03 — Hồ sơ người được tiêm

**F03.1 Trường thông tin** Không hỏi tỉnh / thành khi tạo hoặc sửa hồ sơ. Với vaccine TCMR đang triển khai dần, hiển thị thông báo về khả năng triển khai tại địa phương theo F05.4a.
| Trường | Bắt buộc | Ghi chú |
|---|---|---|
| Biệt danh | Có | Ví dụ "Tôi", "Mẹ", "Bé Na". Không cần họ tên thật |
| Ngày sinh | Không | 4 mức: đủ ngày / tháng-năm / chỉ năm / không nhập |
| Giới tính | Không | Nam / Nữ / để trống |
| Cờ mang thai | Không | Không nằm trên biểu mẫu hồ sơ: có trang riêng (F05.6, F05.7) |
| Tình trạng lịch sử tiêm | Có | Xem F03.6 (lựa chọn "Không nhớ lịch sử thời nhỏ" → F04.5) |

- **Ngày sinh.** Người dùng chọn "Đủ ngày, tháng, năm", "Chỉ tháng và năm", "Chỉ năm" hoặc "Không nhập", rồi tự gõ. Đổi lựa chọn rồi đổi lại thì phần đã gõ vẫn còn, và ô đang ẩn không bị kiểm tra. Ngày và tháng gõ không cần số 0 ở đầu. Các ô có ghi chú "Năm gồm 4 chữ số."
- **Ngày sinh bị từ chối:** ngày không có thật, năm ngoài khoảng 1900 đến 2199, và ngày sinh nằm hẳn sau hôm nay (tháng hiện tại và năm hiện tại được chấp nhận). "Hôm nay" là ngày theo giờ Việt Nam.
- **Thông báo lỗi.** Khi không lưu được vì lỗi nhập, mọi giá trị đã gõ vẫn còn và app nói bằng chữ cần làm gì:
  - biệt danh để trống hoặc chỉ có dấu cách: "Hãy nhập biệt danh."
  - ngày sinh để trống hoặc điền dở: "Hãy nhập ngày sinh, hoặc chọn “Không nhập”."
  - ngày không có thật: "Ngày này không có thật. Hãy kiểm tra lại, hoặc chọn mức ít chi tiết hơn."
  - năm không gồm đúng 4 chữ số, hoặc trước 1900: "Năm cần đủ 4 chữ số, từ 1900 trở đi."
  - ngày sinh nằm hẳn sau hôm nay, kể cả năm sau 2199: "Ngày sinh không thể sau hôm nay."
  - chưa chọn tình trạng lịch sử tiêm: "Hãy chọn một mục."
- Lưu hồ sơ xong, app báo "Đã lưu hồ sơ “Bé Na”."

**F03.2 Hồ sơ "Tôi"**
- Tuỳ chọn: chỉ tạo khi user chọn "Bản thân" ở onboarding hoặc thêm sau trong cài đặt.
- Mỗi tài khoản, và dữ liệu khách trên một thiết bị, có **tối đa một** hồ sơ được đánh dấu "Tôi". Hồ sơ "Tôi" thứ hai bị từ chối: "Thiết bị này đã có hồ sơ của bạn." Giới hạn này cũng áp dụng khi mở tệp. Nếu tệp sẽ thêm một hồ sơ "Tôi" và thiết bị đã có hồ sơ "Tôi", hồ sơ mới trở thành hồ sơ người thân. Nếu chưa có, biểu mẫu hỏi "Hồ sơ “Tôi” trong tệp là của bạn hay của người khác?" với hai lựa chọn "Của tôi" và "Của người khác"; chọn "Của người khác" thì đó là hồ sơ người thân. Khi thiết bị chưa có hồ sơ "Tôi", app đợi người dùng trả lời rồi mới thêm hồ sơ. Nếu một thẻ khác thêm hồ sơ "Tôi" trong lúc câu hỏi đang hiện, app vẫn mở tệp khi chưa có câu trả lời và thêm hồ sơ "Tôi" trong tệp như hồ sơ người thân. Nếu vẫn cần trả lời mà người dùng bấm mở tệp, trang báo "Hãy chọn một mục."
- Hồ sơ "Tôi" xưng "bạn"; hồ sơ người thân dùng biệt danh ("Bé Na nên tiêm…").

**F03.3 Độ đầy đủ thông tin**
- Mỗi hồ sơ hiển thị chỉ báo "Độ đầy đủ thông tin" và gợi ý trường cần bổ sung để gợi ý chính xác hơn.
- Với trẻ dưới 2 tuổi chưa có ngày sinh đầy đủ: nhắc nhẹ "Nên nhập ngày sinh đầy đủ cho trẻ nhỏ" (không bắt buộc).

**F03.4 Giao diện cá nhân / gia đình — tự suy ra, không có công tắc**
- **1 hồ sơ** → giao diện cá nhân: vào thẳng trang gợi ý của hồ sơ đó; không có thanh chuyển hồ sơ; link nhỏ "+ Thêm người thân".
- **≥ 2 hồ sơ** → giao diện gia đình: trang "Tổng quan gia đình" với thẻ từng người, sắp theo mức độ cần chú ý (số mục quá hạn / đến hạn); có thanh chuyển hồ sơ. Các mục ⚪ "Chưa nhập" (F03.6) và các mục ở khối ngoài 5 nhóm (F05.4a, kể cả "Chưa tới lịch tiêm") **không tính** vào mức độ cần chú ý.
- Xoá bớt về còn 1 hồ sơ → tự quay về giao diện cá nhân.
- Cài đặt có mục **"Người thân"** để thêm / sửa / xoá hồ sơ.
- Khi chưa có trang tổng quan gia đình, app đưa người dùng tới danh sách hồ sơ, kể cả khi chỉ có một hồ sơ. Danh sách này chứa phần thêm / sửa / xoá đó: "+ Thêm người thân" và, khi chưa có hồ sơ "Tôi", "+ Thêm hồ sơ của bạn".
- Danh sách cho biết mỗi hồ sơ có bao nhiêu mũi tiêm, "3 mũi tiêm", kể cả khi chưa có mũi nào ("0 mũi tiêm"), và có link "Lịch sử tiêm" dẫn tới các mũi đó (F04.1). Mỗi hồ sơ cũng có link "Gợi ý tiêm" dẫn tới trang gợi ý của hồ sơ (F05.14).

**F03.5 Xác nhận khi tạo hồ sơ hoặc đổi ngày sinh của người lớn khác**
- Với hồ sơ **không phải "Tôi"**, cần xác nhận nếu tính từ ngày sinh sớm nhất có thể thì hôm nay người đó **từ 18 tuổi trở lên**, hoặc nếu chưa nhập ngày sinh. Kiểm tra khi tạo hồ sơ và khi đổi ngày sinh của hồ sơ chưa có bản đồng ý này. Hiện ô tick bắt buộc, không tick sẵn — *"Tôi là người giám hộ, hoặc đã được người này đồng ý cho lưu thông tin tiêm chủng"*.
- Hồ sơ trẻ em dùng xác nhận chung ở F02.3.
- Khách không bị hỏi xác nhận này: hồ sơ chỉ nằm trên thiết bị (F01.2). Câu hỏi được đặt ra khi chuyển hồ sơ vào tài khoản (F01.3).
- Lưu **bản ghi đồng ý theo cặp (tài khoản, hồ sơ)** ngay từ MVP — cũng là nền cho việc chuyển / tách hồ sơ sau này (§6).

**F03.6 Tình trạng lịch sử tiêm khi tạo hồ sơ** (phân biệt "chưa nhập" với "chưa tiêm")
- Câu hỏi **bắt buộc** khi tạo hồ sơ, ba lựa chọn:
  1. **"Đã có mũi tiêm, tôi sẽ nhập"** → hồ sơ ở trạng thái **"Chưa nhập xong"**: chỉ các mốc có ngày đến hạn **trước thời điểm user chọn lựa chọn này** mà chưa có bản ghi mới hiện ⚪ "Chưa nhập — kiểm tra sổ tiêm", không thành 🔴. Mốc đến hạn sau thời điểm đó được tính bình thường theo F05.4. Hồ sơ thoát trạng thái này khi user bấm **"Tôi đã nhập xong"**, hoặc tự thoát sau một lần lưu khi không còn gì phải nhập (**việc tự động thoát**, bên dưới). Một bệnh còn chờ nhập khi một đánh giá của nó là ⚪ "Chưa nhập" ở bất kỳ đầu nào của khoảng ngày sinh. Để xét điều này, bộ máy cũng xét mũi có thể là mũi bổ sung (F05.2) theo cả hai cách, tính vào phác đồ và tách ra. Mốc đến hạn trước thời điểm chọn theo một trong hai cách ở đây cũng tính là ⚪ "Chưa nhập", nên bệnh đó vẫn chờ nhập. Việc này xét **theo từng mốc, không theo từng bệnh**: nhập mũi 1 của phác đồ 3 mũi thì bệnh đó vẫn chờ nhập khi mũi 2 vẫn là ⚪ "Chưa nhập".
  - Một bệnh hết chờ nhập khi không còn mốc nào của nó là ⚪ "Chưa nhập": các mũi đã được ghi, bệnh có khai báo về lịch sử (F04.2 mức 5, nút nhanh bên dưới), có khai báo ghi nhận đang hiệu lực (F04.6), hoặc chắc chắn đã quá tuổi (F05.11 tầng 5). Các mốc sau một mũi mức 4 không tính là chờ nhập. Khai báo ghi nhận không nói đã tiêm những mũi nào, nên việc tự động thoát không tính đến nó.
  - Bộ máy trả về danh sách các bệnh còn chờ nhập, để server và client cùng đọc một trường. Riêng danh sách này không quyết định việc tự động thoát. Danh sách được tính trước khi áp dụng khối tạm ngưng (F11.8) và khối mang thai (F05.7), nên tạm ngưng không giữ lại cũng không giải phóng bệnh nào. Mang thai có thể thêm một bệnh, vì nó có thể đổi phác đồ được tính (F05.7).
  - Hồ sơ không có ngày sinh chỉ thoát trạng thái này bằng nút "Tôi đã nhập xong".
  - Hồ sơ ở trạng thái "Chưa nhập xong" phải có thời điểm chọn lựa chọn này; thiếu thời điểm thì dữ liệu đầu vào không hợp lệ (F05.1). Thời điểm được tính theo ngày lịch giờ Việt Nam, và "trước" là trước hẳn: mốc đến hạn đúng ngày đó được tính bình thường. Một mốc được coi là đến hạn trước thời điểm đó khi nó đến hạn trước thời điểm đó theo quy tắc của bất kỳ phiên bản nào mà kết quả đã được đối chiếu (F05.1); điều này cũng áp dụng cho ngày tạo khai báo "chưa rõ" (F04.2).
  2. **"Không nhớ lịch sử thời nhỏ"** → F04.5.
  3. **"Chưa tiêm mũi nào"** → bộ máy coi là chưa tiêm, tính bình thường.
- **Hồ sơ người lớn đã qua tuổi phác đồ thơ ấu, ở lựa chọn 1 hoặc 2** (người lớn: hôm nay từ 18 tuổi trở lên tính từ ngày sinh muộn nhất có thể) (lựa chọn 3 tính bình thường, có thể có 🔴): với mốc đã qua của các bệnh còn trong độ tuổi tiêm và chưa có bản ghi, hiện ⚪ "Bạn đã từng tiêm chưa?" (ở lựa chọn 1 thay cho nhãn "Chưa nhập"; ở lựa chọn 2 nằm trong nhóm "Nên hỏi bác sĩ hoặc xét nghiệm" của F04.5) kèm nút nhanh **Đã tiêm / Chưa tiêm / Không nhớ** trên trang gợi ý (F05.14). Chỉ thành 🔴 khi user chọn "Chưa tiêm". "Đã tiêm" tạo mũi mức 4; "Không nhớ" tạo khai báo theo bệnh "chưa rõ" (mức 5); "Chưa tiêm" tạo khai báo theo bệnh **"đã xác nhận chưa tiêm"** → bộ máy tính bình thường (có thể 🔴). Huỷ được như ghi nhận F04.6. Hai khai báo này là **khai báo về lịch sử** (F04.6): khi bệnh đó có mũi tiêm thì dữ liệu mũi tiêm được ưu tiên; ngược lại, chúng được ưu tiên hơn tình trạng lịch sử. Các bệnh chắc chắn đã quá tuổi (ví dụ Rota, Hib ở người lớn) không có nút nhanh và vào khối "Không còn trong độ tuổi tiêm" (F05.11).
  - **Mục nào có nút.** Mục ⚪ có `NOT_ENTERED` hoặc `FORGOT_CHILDHOOD` mang `variant: everVaccinated`, và không có `SUSPENDED`. Trang gợi ý chỉ dựa vào kết quả của bộ máy, không đọc tuổi, tình trạng hay ngày nào cho việc này. Trẻ em, bệnh chắc chắn đã quá tuổi, bệnh đã có mũi tiêm, bệnh đã có khai báo "chưa rõ" hoặc "đã xác nhận chưa tiêm", bệnh đang tạm ngưng và mọi mục trong một khối đều không có nút. Bộ máy vẫn giữ dấu này ở bệnh tạm ngưng và trong "Trong thai kỳ", "Đã ghi nhận", nhưng ở đó không hỏi gì.
  - **Câu hỏi dành cho ai.** Hồ sơ "Tôi" ghi "Bạn đã từng tiêm chưa?". Hồ sơ khác được hỏi theo biệt danh, "“Mẹ” đã từng tiêm chưa?": chữ "Bạn" trên hồ sơ của mẹ sẽ thu lịch sử của nhầm người (F03.2). Tên tiếp cận (accessible name) của nút thêm tên bệnh: "Đã tiêm, Sởi", "Chưa tiêm, Sởi", "Không nhớ, Sởi". Mỗi bệnh được hỏi riêng, vì một câu trả lời chung cho tất cả sẽ khẳng định chắc chắn về những bệnh chưa ai đọc.
  - **Một lần chạm lưu gì**, không hỏi xác nhận:
    - "Đã tiêm": một mũi tiêm mức 4 (F04.2) cho đúng bệnh này và không gì khác, như biểu mẫu mũi tiêm lưu. ID của mũi là một UUIDv7 tạo khi câu hỏi hiện ra, mỗi bệnh một ID (SAD §6.3).
    - "Chưa tiêm" lưu khai báo "đã xác nhận chưa tiêm", "Không nhớ" lưu khai báo "chưa rõ", như trang của một bệnh lưu, kèm ngày theo giờ Việt Nam (F04.6).
    - Ghi nhận hoãn đã hết hạn không làm mất câu hỏi. "Chưa tiêm" và "Không nhớ" thay thế nó, như mọi ghi nhận mới; bên cạnh mũi tiêm của "Đã tiêm" thì nó vẫn còn và không có tác dụng gì.
  - **Hoàn lại câu trả lời.** "Đã tiêm" thì xoá mũi đó trong "Lịch sử tiêm", hai câu kia thì dùng "Sửa ghi nhận" trên mục rồi "Xoá ghi nhận này". Khi đó câu hỏi hiện lại, miễn là tình trạng lịch sử vẫn là lựa chọn 1 hoặc 2. Sau khi đã tự động thoát (bên dưới) thì không còn là lựa chọn nào trong hai: mục được tính bình thường, thường là 🔴, và câu hỏi chỉ trở lại khi đặt lại "Đã có mũi tiêm, tôi sẽ nhập". Không nút nào có trạng thái đang bấm: câu hỏi mất theo câu trả lời, và dòng trạng thái nói đã lưu gì (F05.14). Sau đó mục ghi lựa chọn bằng chữ (F05.13). Chỉ bệnh mà một mũi là đủ thì không, vì khi đó bệnh nằm trong "Đã hoàn thành": "Lịch sử tiêm" cho thấy mũi đó.
  - **Chỉ lưu câu trả lời khi câu hỏi còn đứng.** Giao dịch ghi kiểm tra rằng bệnh chưa có mũi tiêm, và có đúng ghi nhận như lúc trang hiện câu hỏi, hoặc không có ghi nhận nào. Nếu không thì không lưu gì, trang hiện trạng thái hiện tại, và mục ghi "Chưa lưu, vì thông tin về Sởi vừa thay đổi ở một thẻ khác. Hãy xem lại gợi ý." Nhờ đó một thẻ chưa cập nhật không thêm được mũi không nhớ ngày bên cạnh một mũi có ngày (có thể làm phác đồ hiện là đã hoàn thành), cũng không thay được "Bác sĩ khuyên không tiêm".
  - **Trả lời lại đúng câu đó là thành công**, không đổi gì, và hiện câu thường lệ: bệnh có mũi mang ID này và không có mũi khác, hoặc không có mũi nào và có ghi nhận cùng loại. Nhờ đó chạm đúp hay Enter hai lần không bị báo là chưa lưu.
  - **Ghi không được** thì không lưu gì, câu hỏi vẫn còn, và mục báo như một nút lưu (F01.2): "Chưa lưu được. Hãy thử lại.", cùng các dạng khác khi VaxBook đã đổi bản. Hồ sơ đã bị xoá ở thẻ khác không sống lại: "Chưa lưu được vì hồ sơ này đã bị xoá."
- Cũng ghi được "Chưa tiêm mũi nào" cho một bệnh, trên trang của một bệnh (F04.6), với mọi hồ sơ. Uốn ván của người lớn đang 🟠 vì giả định đã tiêm đủ mũi cơ bản (F05.12) không bao giờ có nút nhanh, nên thiếu cách này thì không ai sửa được giả định đó.
- Đổi được lựa chọn này trong cài đặt hồ sơ. Biểu mẫu sửa hồ sơ có ba lựa chọn trên, và chỉ có thêm "Tôi đã nhập xong" khi đó là tình trạng đang lưu.
- Với khách, "Tôi đã nhập xong" là một nút trên trang "Lịch sử tiêm" của hồ sơ (F04.1), chỉ hiện khi hồ sơ đang "Chưa nhập xong". Nút này lưu trạng thái mới cùng ngày hôm nay theo giờ Việt Nam, và app báo "Đã lưu hồ sơ “Bé Na”." Nút không ghi đè tình trạng mà một thẻ khác vừa đổi. Lưu không được thì trang báo "Chưa lưu được. Hãy thử lại."; khi đã có bản mới thì báo như biểu mẫu (F01.2) nhưng không có câu về nội dung đã nhập, vì trang này không có gì để nhập. Biểu mẫu sửa hồ sơ đặt lại tình trạng được, nên lỡ bấm vẫn hoàn lại được. Nút biến mất khi trạng thái đã được lưu, và sau đó trang không nhận lần chạm nào trong nửa giây, để lần chạm thứ hai của một lần chạm đúp không bấm vào link vừa dời vào chỗ của nút. Khi trang mở ra và khi tên các bệnh tải xong cũng vậy, vì chúng làm dời những gì ở bên dưới.
- Trang gợi ý (F05.14) cho biết hồ sơ đang ở trạng thái này: "Hồ sơ này ở trạng thái “Chưa nhập xong”, nên mũi còn thiếu có thể đã quá hạn mà chưa hiện là quá hạn. Khi đã nhập đủ các mũi, hãy chọn “Tôi đã nhập xong” trong “Lịch sử tiêm”."
- **Việc tự động thoát.** Một mục nhập sai hoặc một ghi nhận cũng có thể làm danh sách bệnh chờ nhập trống quá sớm, và sau khi thoát thì mũi còn thiếu có thể hiện là quá hạn. Vì vậy bên an toàn là ở lại, và riêng danh sách không quyết định.
  - **Lần lưu nào có thể dẫn tới:** thêm hoặc sửa một mũi bằng biểu mẫu mũi tiêm, một câu trả lời nhanh, và "Không nhớ đã tiêm hay chưa" hoặc "Chưa tiêm mũi nào" trên trang của một bệnh (F04.6). Bốn khai báo ghi nhận thì không, vì chúng không nói đã tiêm những mũi nào. Không gì khác dẫn tới: không phải mở một trang, sang ngày mới, phiên bản bộ quy tắc mới hay rollback, tạm ngưng, tick miễn trừ, đổi hồ sơ, hay xoá một mũi tiêm hoặc một ghi nhận.
  - **Xét thế nào:** gọi bộ máy thêm hai lần trên hồ sơ như lần lưu để lại, một lần với tình trạng "Chưa nhập xong", một lần với "Tôi đã nhập xong". Cả hai bỏ ra những gì có thể che một mũi còn thiếu: tạm ngưng, mang thai, các khai báo ghi nhận, và khai báo về lịch sử của bệnh đã có mũi tiêm. Vì vậy ghi nhận hoãn đang hiệu lực giữ hồ sơ lại chừng nào mũi còn thiếu. Trừ khi giới tính của hồ sơ là nam, hai lần gọi đó chạy thêm một lượt với một thai kỳ bắt đầu từ hôm nay, cho điều kiện 4.
  - **Cần đủ tất cả:**
    1. tình trạng là "Chưa nhập xong" và hồ sơ có ngày sinh;
    2. bộ máy không trả về bệnh chờ nhập nào, cả với hồ sơ như sau lần lưu lẫn trong lần gọi thứ nhất, và không mũi nào là của một bệnh mà bộ quy tắc hiện hành không có (F04.1), vì bộ máy không xét gì về bệnh đó. Một giới hạn đã biết: bệnh chưa có mũi nào và đã quá tuổi bắt đầu thì không chờ nhập (F05.11 lớp 5), nên gia đình nhập các mũi Rota của em bé sau cùng có thể thấy hồ sơ tự thoát trước đó;
    3. trong lần gọi thứ nhất, không bệnh nào đã có mũi là ⚪, trừ khi `PREVIOUS_DOSE_DATE_UNKNOWN` là lý do duy nhất của nó trong số những lý do F05.13 chỉ đặt trên ⚪; và không bệnh nào có `IMPLIED_EARLIER_DOSES`. Mục nhập như vậy nhiều khả năng sẽ được sửa. Mũi không nhớ ngày không giữ hồ sơ lại, vì nó được tính là đã nhập. Đây là một quy tắc cho mọi mã như vậy, kể cả mã thêm sau này, và nó đọc mã, không đọc các dòng trên trang, là thứ mà tạm ngưng che mất. Nơi user không sửa được gì thì hồ sơ ở lại trạng thái này và nút vẫn còn;
    4. cả hai lần gọi cho mọi bệnh cùng một nhóm hoặc khối và cùng một mũi tiếp theo. Bộ máy trả lời điều này, không phải một quy tắc của app. Ví dụ, điều này giữ lại người lớn có uốn ván 🟠 vì giả định đã tiêm đủ mũi cơ bản (F05.12): bệnh đó không chờ nhập, và ở "Tôi đã nhập xong" nó sẽ là 🔴 như mũi đầu. Điều này cũng phải đúng với thai kỳ. Một thai kỳ được ghi về sau sẽ loại các vaccine sống (F05.7), và khi đó phác đồ khác có thể được tính, là phác đồ đã đến hạn từ lâu: ⚪ "Chưa nhập" nếu hồ sơ còn ở lại, 🔴 nếu đã thoát.
  - **Là một phần của lần lưu.** Một giao dịch ghi mũi tiêm hoặc ghi nhận cùng trạng thái mới, nên thẻ khác không đổi được hồ sơ giữa lúc kiểm tra và lúc thoát. Trạng thái chỉ đổi khi lúc đó vẫn là "Chưa nhập xong", và `historyStatusAt` nhận ngày hôm nay theo giờ Việt Nam, như với nút. Lưu lỗi thì không đổi cả hai.
  - **Chỉ khi đã tick và bộ máy đã sẵn sàng.** Web app chỉ xét khi phiên bản hiện hành của miễn trừ đã được chấp nhận (F02.2), đọc trong chính giao dịch ghi, và bộ máy đã được tải cho ngày hôm nay theo giờ Việt Nam: bộ máy của một ngày trước có thể không biết quy tắc hay tạm ngưng của hôm nay. Nếu không, hoặc khi một lần gọi bộ máy bị đứt, lần lưu vẫn được lưu như thường, trạng thái không đổi, và về sau cũng không có việc thoát cho lần lưu đó. Lần lưu có cảnh báo (F04.4) không bao giờ dẫn tới thoát. Biểu mẫu mà user rời đi, ví dụ bằng "Huỷ", khi lần lưu của nó còn đang chạy cũng vậy, và câu trả lời nhanh mà user rời trang trong lúc nó đang được lưu cũng thế: nội dung vẫn có thể được lưu, nhưng không ai đọc được thông báo.
  - **Thông báo.** Sau lần lưu đã đưa hồ sơ ra khỏi trạng thái, dòng trạng thái của trang được dẫn tới ghi, dưới câu của lần lưu: "VaxBook không thấy còn mũi nào cần nhập, nên hồ sơ đã chuyển sang “Tôi đã nhập xong”. Từ nay mũi còn thiếu có thể hiện là quá hạn. Nếu vẫn còn mũi chưa nhập, hãy vào “Sửa hồ sơ” và chọn lại “Đã có mũi tiêm, tôi sẽ nhập”." Trang đó là "Lịch sử tiêm" sau khi lưu mũi tiêm, và trang gợi ý sau một câu trả lời nhanh hoặc một ghi nhận.
  - API tài khoản chưa làm việc này. Khi làm, nó theo cùng quy tắc.

### F04 — Lịch sử tiêm

**F04.1 Nhập một mũi tiêm**
| Trường | Bắt buộc | Ghi chú |
|---|---|---|
| Bệnh | Có | Chọn một hoặc nhiều bệnh trong bộ quy tắc |
| Sản phẩm | Không | Chọn một sản phẩm trong danh mục, gõ tên hoặc để trống. Khi chọn sản phẩm, hệ thống đánh dấu sẵn các bệnh sản phẩm liệt kê. Người dùng có thể chọn thêm hoặc bỏ chọn bất kỳ bệnh nào. Với bệnh sản phẩm không liệt kê, mũi được tính như không rõ sản phẩm (F05.3) |
| Ngày tiêm + độ chính xác | Có (độ chính xác) | Xem F04.2 |
| Số thứ tự mũi | Không | Tự suy **theo từng bệnh** của mũi đó từ thứ tự thời gian (ví dụ mũi 6in1 đầu tiên là mũi 2 viêm gan B nhưng mũi 1 Hib); user nhập được, và bản ghi mũi tiêm chỉ hiện số do user nhập. Số mũi user nhập lớn hơn số bản ghi → coi như có các mũi trước ở mức 4 (**mũi ngầm định**, F04.2). Các mũi mức 4 không có số thứ tự được dùng để lấp các chỗ trống dưới một số thứ tự đã nhập trước khi suy ra mũi ngầm định nào, và chỉ suy ra mũi ngầm định tới số mũi của phác đồ dài nhất được chọn cho bệnh. Gợi ý báo cho user khi các mũi được tính mà không có bản ghi: "Tính như đã tiêm mũi 1, 2 dù chưa có trong lịch sử — kiểm tra lại số thứ tự mũi" |
| Nơi tiêm | Không | Văn bản tự do, có gợi ý TCMR, VNVC, Long Châu và "Nước ngoài" |
| Số lô | Không | |
| Ghi chú | Không | |

- Cho phép mũi tiêm có sản phẩm **ngoài danh mục** (ví dụ tiêm ở nước ngoài): nhập tên tự do và tự chọn các bệnh tương ứng.
- Với bệnh **chỉ thông tin** (`scheduling` là `infoOnly` hoặc `pregnancyInfoOnly`), thông báo *"VaxBook không nhắc lịch cho bệnh này, hãy theo lịch hẹn của cơ sở y tế"* nằm ngay dưới ô chọn chừng nào bệnh còn được đánh dấu, kể cả khi chọn vaccine làm ô được đánh dấu hoặc khi mở biểu mẫu của một mũi đã lưu. Thông báo không có nút đóng và được nhắc lại sau mỗi lần lưu (F04.4), nên không thể bỏ qua. Người dùng vẫn lưu được mà không cần xác nhận đã đọc. Mũi tiêm được ghi vào lịch sử tiêm. Trang gợi ý liệt kê bệnh trong khối "Chỉ lưu trữ" (F05.4a), hoặc trong khối "Trong thai kỳ" nếu bệnh có loại `pregnancyInfoOnly` và hồ sơ đang mang thai (F05.7).
- **Không** upload ảnh sổ tiêm trong MVP.
- **Các trang.** Mỗi hồ sơ có trang "Lịch sử tiêm", mở bằng link cùng tên ở danh sách hồ sơ (F03.4). Trang hiện biệt danh của hồ sơ, các mũi tiêm, "Thêm mũi tiêm", "Về danh sách hồ sơ", link "Sửa hồ sơ" và link "Gợi ý tiêm" dẫn tới trang gợi ý của hồ sơ (F05.14). Khi chưa có mũi nào, trang ghi "Chưa có mũi tiêm nào." Mỗi mũi có "Sửa", mở trang "Sửa mũi tiêm". Trang thêm và trang sửa mũi tiêm cũng hiện biệt danh, để mũi tiêm vào đúng hồ sơ.
- **Biểu mẫu** bắt đầu bằng "Tên vaccine", rồi đến "Bệnh", kèm "Chọn mọi bệnh mà mũi này phòng. Nếu một buổi tiêm hai vaccine, hãy nhập thành hai mũi." Các trường còn lại là "Ngày tiêm" (F04.2), ô số mũi không bắt buộc cho mỗi bệnh đã chọn như "Mũi thứ mấy, Ho gà", "Nơi tiêm", "Số lô" và "Ghi chú". Bỏ chọn một bệnh rồi chọn lại thì số đã gõ vẫn còn. Chỉ lưu và kiểm tra số mũi của bệnh đang được chọn. Văn bản được bỏ khoảng trắng ở hai đầu và không lưu nếu để trống.
- **Vaccine.** Danh sách chọn bắt đầu bằng "Không rõ tên vaccine", là lựa chọn ban đầu của mũi mới khi chưa có bệnh nào được đánh dấu, rồi đến "Vaccine khác (tự nhập)" và các sản phẩm đang dùng theo thứ tự trong bộ quy tắc. Khi có sản phẩm đang dùng để chọn, danh sách ghi "Khi chọn một vaccine trong danh sách, VaxBook đánh dấu sẵn ở dưới các bệnh mà vaccine đó phòng. Hãy đối chiếu với sổ tiêm." Chọn sản phẩm khác thì đánh dấu các bệnh sản phẩm đó liệt kê. Khi mở biểu mẫu sửa, các bệnh đã lưu được đánh dấu. Chọn lại vaccine đã lưu, chọn không rõ tên hoặc chọn tự nhập tên thì khôi phục các bệnh đã lưu, có tính đến những thay đổi bằng tay. Các bệnh đã lưu nằm ngoài danh sách của sản phẩm đã lưu được tính là đã chọn bằng tay. Các dấu chọn bằng tay được giữ khi đổi vaccine. Bỏ chọn một bệnh sẽ xoá dấu chọn bằng tay và chỉ giữ bệnh đó ở trạng thái bỏ chọn với lựa chọn vaccine lúc đó. Chỉ lưu các bệnh đã chọn. "Vaccine khác (tự nhập)" hiện ô "Nhập tên vaccine". Khi có sản phẩm đang dùng để chọn, ô ghi "VaxBook không tự đối chiếu tên này. Nếu vaccine có trong danh sách ở trên, hãy chọn ở đó." Tên đã gõ vẫn còn khi biểu mẫu mở và chỉ được đọc khi chọn tự nhập. Để trống tên thì không lưu sản phẩm hay tên. Sản phẩm đã lưu nhưng đã ngừng hiện ở đúng vị trí trong danh sách, còn mã đã lưu mà bộ quy tắc không có hiện ngay sau hai lựa chọn đầu. Nhãn của chúng hiện bên dưới danh sách (F11.3). Tab đang mở vẫn hiện danh mục cũ cho đến khi tải lại.
- **Danh sách** xếp mũi mới nhất lên trước, mũi không có ngày xếp cuối. Trong cùng một tháng hoặc một năm, mũi chỉ ghi tháng hoặc năm đó đứng sau các mũi có ngày cụ thể hơn. Ngày hiện dạng "15/03/2020", "03/2020", "2020" hoặc "Không nhớ ngày". Mỗi mũi hiện các bệnh và ngày tiêm. Dòng vaccine hiện tên đã gõ, tên sản phẩm đang dùng, tên sản phẩm đã ngừng kèm nhãn hoặc nhãn của sản phẩm không còn trong danh mục (F11.3). Mũi không có sản phẩm hay tên gõ tay thì không có dòng vaccine. Số mũi chỉ hiện khi người dùng đã nhập, ví dụ "Ho gà (mũi 2)". Gợi ý gọi tên mũi đã ghi theo ngày (F05.13), không cho số mũi, và app không tự tính ra.
- **Tên bệnh** lấy từ bộ quy tắc hiện hành. Bệnh mà bộ quy tắc không còn được ghi là "Không còn trong danh mục". Ở biểu mẫu sửa, bệnh đó vẫn được chọn dưới tên này, nên lưu lại vẫn giữ, trừ khi user bỏ chọn, và mũi tiêm xoá được. Không chọn được bệnh đó cho một mũi chưa có nó. Trang gợi ý (F05.14) không có gợi ý cho bệnh như vậy, vẫn hiện kết quả của các bệnh khác và ghi "Có mũi tiêm cho bệnh không còn trong danh mục, nên không có gợi ý cho bệnh đó."
- **Khi chưa có danh sách bệnh.** Mũi đã lưu hiện ngay cùng ngày tiêm và tên vaccine đã gõ. Tên bệnh và dòng vaccine của mũi có sản phẩm hiện sau khi có bộ quy tắc. Trong lúc tải, trang ghi "Đang tải danh sách bệnh…". Nếu không tải được, trang ghi "Không tải được danh sách bệnh. Dữ liệu của bạn vẫn còn trên thiết bị này." kèm "Thử lại". Biểu mẫu cũng hiện thông báo này ở chỗ chọn bệnh. Muốn thêm mũi mới thì cần có danh sách. Mũi đã lưu vẫn sửa được và giữ nguyên các bệnh cùng số mũi. Danh sách chọn vaccine không hiện. Có thể sửa tên đã gõ trong ô "Nhập tên vaccine". Nếu đã lưu sản phẩm, biểu mẫu ghi "Tên vaccine đã lưu vẫn được giữ." Nếu biểu mẫu chưa hiện trường vaccine, lần lưu giữ vaccine theo dữ liệu trong giao dịch ghi, kể cả thay đổi từ tab khác. Thử lại không làm mất phần đã gõ. Ô nhập tên và tiêu điểm của ô được giữ khi tải xong danh sách.

**F04.2 Độ chính xác ngày tiêm (5 mức)**
| Mức | Ý nghĩa | Xử lý trong bộ máy gợi ý |
|---|---|---|
| 1 | Đúng ngày | Tính bình thường |
| 2 | Chỉ nhớ tháng/năm | Coi là **cuối tháng** (không quá hôm nay) khi tính mũi kế tiếp |
| 3 | Chỉ nhớ năm | Coi là **cuối năm** (không quá hôm nay) khi tính mũi kế tiếp |
| 4 | Không nhớ thời gian, chắc chắn đã tiêm | Tính là đã có mũi. Nếu đây có thể là mũi gần nhất thì không tính được hạn mũi sau → ⚪ "{mũi}: cần kiểm tra sổ tiêm / hỏi bác sĩ" ({mũi} gọi tên mũi đó, F05.13), trừ khi bệnh chắc chắn đã quá tuổi (F05.11). Với mũi nhắc lại định kỳ sau một mũi cuối ở mức 4, áp dụng hành vi của quy tắc khi mũi cuối không rõ (F05.12). Mũi có ngày tiêm sau nó được tin là hợp lệ (F05.10) |
| 5 | Không nhớ đã tiêm hay chưa | Không tạo bản ghi mũi tiêm; tạo **khai báo theo bệnh = "chưa rõ"** cho hồ sơ (một khai báo về lịch sử, F04.6; DiseaseDeclaration, §5) → gợi ý kèm ghi chú "Chưa rõ đã tiêm hay chưa — bác sĩ có thể chỉ định xét nghiệm kháng thể hoặc tiêm bù". Khai báo chỉ áp dụng cho các mốc có ngày đến hạn **trước ngày tạo khai báo**. Các mốc sau chỉ được tính bình thường khi mũi 1 đến hạn đúng ngày đó hoặc sau đó: bệnh chưa có mũi nào mà mũi 1 đã đến hạn trước ngày đó thì vẫn ⚪ cả khi một mũi sau của phác đồ đến hạn, trừ mũi nhắc lại của người lớn (F05.12). Khi đang mang thai, ghi chú là câu khác (F05.13) |

Ngày của một mũi tiêm được chọn và gõ như ngày sinh (F03.1): "Đủ ngày, tháng, năm" (mức 1, được chọn sẵn), "Chỉ tháng và năm" (mức 2), "Chỉ năm" (mức 3) hoặc "Không nhớ ngày, nhưng chắc chắn đã tiêm" (mức 4). Mức 5 không phải ngày của một mũi tiêm mà là một khai báo theo bệnh, nên biểu mẫu mũi tiêm không có; mức này được nhập trên trang của một bệnh (F04.6), và người lớn còn nhập được bằng "Không nhớ" trên trang gợi ý (F03.6).

Một gợi ý gắn nhãn **"⚠️ dựa trên thông tin ước lượng"** đúng khi bộ máy đánh dấu `estimated`: gợi ý dựa trên ngày sinh không đầy đủ hoặc không nhập, trên một mũi mức 2–4 hay mũi ngầm định của bệnh, hoặc trên một phác đồ được tính là đã đủ dù có mũi ghi tên vaccine ngoài danh mục (`PRODUCT_NOT_IN_CATALOG`), hoặc là mũi nhắc lại được coi là đến hạn vì mũi cuối không rõ (F05.12). Khai báo mức 5 không thêm nhãn: nó cho một mục ⚪ tự nói điều đó. Mục đang tạm ngưng không hiện nhãn (F05.13).

Quy ước ngày ước lượng:
- Mũi mức 2–3 có khoảng ngày **[đầu kỳ, min(cuối kỳ, hôm nay)]**. Khoảng đã giới hạn tới hôm nay này được dùng chung cho việc xếp thứ tự, kiểm tra mũi hợp lệ (F05.10) và tính mũi kế tiếp.
- Ngày quy đổi khi tính mũi kế tiếp = điểm cuối của khoảng đó = **min(cuối tháng / cuối năm, hôm nay)**.
- Khi xếp thứ tự các mũi, mũi ước lượng dùng khoảng của nó; nếu chồng lấn với mũi khác thì chỉ giải quyết được khi mọi mũi chồng lấn đều có số thứ tự user nhập; nếu không, kết quả của bệnh là ⚪ (`OVERLAPPING_ESTIMATED_DATES`). Các số thứ tự user nhập mâu thuẫn nhau → ⚪ `NUMBERING_CONFLICT`.
- Mũi mức 4 và mũi ngầm định: mũi mức 4 **có số thứ tự** nằm đúng ở số thứ tự đó. Mũi mức 4 **không có số thứ tự** được tính vào số mũi đã tiêm nhưng không có vị trí trong thứ tự thời gian; nếu nó có thể là mũi gần nhất thì mũi kế tiếp là ⚪ `PREVIOUS_DOSE_DATE_UNKNOWN` (theo thứ tự ưu tiên, F05.11).
- Nếu mũi 1 ở mức 4 hoặc là mũi ngầm định mà có quy tắc tính từ mũi đầu (ví dụ HPV 0-2-6), thì mũi có ngày tiêm sớm nhất được dùng thay cho ngày mũi đầu (cách này chỉ có thể đẩy các ngày muộn hơn, nên an toàn theo P1); kết quả gắn nhãn ước lượng, lý do `FIRST_DOSE_DATE_ASSUMED`.

**F04.3 Đổi loại vaccine giữa phác đồ**
- Cảnh báo "Đổi loại vaccine giữa chừng — hỏi bác sĩ" **chỉ hiện** khi bệnh có quy tắc **"yêu cầu cùng sản phẩm"** (một quy tắc đặc biệt cấp bệnh, admin nhập kèm nguồn, ví dụ Rota), và chỉ khi trong các mũi của bệnh không phải mũi bổ sung được phép, cũng không phải mũi có thể là mũi bổ sung (F05.2), có từ hai sản phẩm **đã biết** (trong danh mục hoặc đã ngừng) khác nhau trở lên. Một sản phẩm không rõ hoặc ngoài danh mục tự nó không gây cảnh báo. Cảnh báo chỉ mang tính thông tin, không làm đổi nhóm.
- Các trường hợp kết hợp hợp lệ (ví dụ viêm gan B sơ sinh đơn giá + 6in1) không bị cảnh báo (xem "mũi bổ sung được phép", F05.2).

**F04.4 Sửa / xoá mũi tiêm và kiểm tra dữ liệu nhập**
- Sửa, xoá từng mũi (xoá có xác nhận); gợi ý được tính lại ngay.
- **Chặn lưu** khi: ngày tiêm ở tương lai; ngày tiêm chắc chắn trước ngày sinh (so theo độ chính xác của cả hai).
- **Cho lưu kèm cảnh báo** khi: khoảng cách ngắn hơn tối thiểu; tiêm sau tuổi tối đa; số mũi user nhập mâu thuẫn với thứ tự thời gian. Hệ quả trên gợi ý xem F05.10.
- **Cảnh báo sau khi lưu.** Mũi tiêm được lưu trước rồi mới báo: không hỏi gì trước khi lưu, không chờ và không có hộp thoại, vì một mũi chép từ sổ tiêm có thể đúng dù trông sai. Muốn quay lại thì user chọn "Sửa" ở mũi đó, mà trang sau lần lưu có liệt kê.
  - **Lần lưu nào:** thêm và sửa một mũi bằng biểu mẫu mũi tiêm. Xoá không cảnh báo gì. Câu trả lời nhanh (F03.6) không cần cảnh báo, vì mục của nó ở ngay trước mắt user.
  - **So với gì:** hồ sơ như trong giao dịch ghi, và như sau giao dịch đó. Cảnh báo là một dòng mà một mục có sau lần lưu và trước đó không có, cho một bệnh của mũi được lưu (khi sửa, của mũi trước hoặc sau khi sửa). Nếu chỉ sửa ghi chú thì không lặp lại cảnh báo. Sửa từ một ngày sai sang một ngày sai khác thì cảnh báo lại, vì dòng có ghi ngày. Đổi tên vaccine cũng có thể làm hiện lại cảnh báo nếu dòng có tên vaccine và nội dung dòng thay đổi.
  - **Từ lý do nào:** `DOSE_INVALID`, `DOSE_POSSIBLY_INVALID`, `DOSE_AFTER_MAX_AGE` và `NUMBERING_CONFLICT`. Đó là các trường hợp ở trên; hai mã đầu còn gồm mũi tiêm trước tuổi tối thiểu (F05.10). Cảnh báo là dòng của mục trên trang gợi ý (F05.13), nên dòng mà trang không hiện, vì bệnh đang tạm ngưng, đã ghi nhận, đã quá tuổi hoặc ở "Trong thai kỳ", không phải cảnh báo. Một dòng có thể nêu mũi khác với mũi vừa lưu. Mũi tiêm sau tuổi tối đa không có cảnh báo khi bộ máy chưa biết đó là vaccine nào, ví dụ mũi Rota thứ hai tiêm muộn; khi đó gợi ý ghi "Kiểm tra tên vaccine trong sổ tiêm". `CHECK_PRODUCT_NAME` và `MIXED_PRODUCTS` không cảnh báo: chúng nói về lịch vaccine nào được áp dụng, không kết luận về khoảng cách, tuổi hay số mũi.
  - **Các câu** hiện ở dòng trạng thái của "Lịch sử tiêm" sau lần lưu, mỗi câu một dòng. Nếu bộ quy tắc đã tải xác định được bệnh chỉ thông tin của mũi vừa lưu, tên các bệnh đó được ghi theo thứ tự trong bộ quy tắc, cùng với thông báo ở F04.1 trên một dòng. Dòng này nằm ngay sau "Đã lưu mũi tiêm.", trước "Nên kiểm tra lại:" và trước thông báo tự động thoát. Đây là thông báo riêng, không phải cảnh báo, nên không cần bộ máy gợi ý hay dấu chọn xác nhận miễn trừ trách nhiệm. Thông báo hiện sau mỗi lần lưu, kể cả khi chỉ sửa ghi chú.

| Khi nào | Câu |
|---|---|
| luôn có | "Đã lưu mũi tiêm." |
| có cảnh báo, đứng đầu | "Nên kiểm tra lại:" |
| mỗi cảnh báo | tên bệnh, rồi dòng của trang: "Ho gà — Mũi tiêm ngày 10/06/2025: có thể sớm hơn khuyến cáo — hỏi bác sĩ có cần tiêm lại không". Cùng một dòng cho nhiều bệnh thì hiện một lần, "Ho gà, Uốn ván — …" |
| có cảnh báo, đứng cuối | "Nếu nhập nhầm, hãy chọn “Sửa” ở mũi tiêm cần sửa trong danh sách dưới đây." |

  - **Không có cảnh báo** trước khi tick (F02.2), khi chưa có bộ máy tải cho ngày hôm nay (F03.6), hoặc khi một lần gọi bộ máy bị đứt, và về sau cũng không có. Khi user rời biểu mẫu trong lúc nó còn đang lưu thì app không báo gì, ở trang sau cũng không. Lần lưu không có cảnh báo không hứa gì. Trang gợi ý (F05.14) tính lại gợi ý sau mọi thay đổi.
- **Mũi bị từ chối.** Khi không lưu được vì lỗi nhập, mọi giá trị đã gõ vẫn còn, ô sai được đánh dấu và app nói bằng chữ cần làm gì:
  - chưa chọn bệnh nào: "Hãy chọn ít nhất một bệnh."
  - ngày tiêm để trống hoặc điền dở: "Hãy nhập ngày tiêm, hoặc chọn mức ít chi tiết hơn."
  - ngày không có thật: "Ngày này không có thật. Hãy kiểm tra lại, hoặc chọn mức ít chi tiết hơn."
  - năm không gồm đúng 4 chữ số, hoặc trước 1900: "Năm cần đủ 4 chữ số, từ 1900 trở đi."
  - ngày tiêm nằm hẳn sau hôm nay, kể cả năm sau 2199: "Ngày tiêm không thể sau hôm nay."
  - ngày tiêm nằm hẳn trước ngày sinh: "Ngày tiêm sớm hơn ngày sinh. Hãy kiểm tra lại ngày tiêm hoặc ngày sinh trong hồ sơ." Mũi chỉ ghi năm, đúng năm sinh, được chấp nhận; hồ sơ không nhập ngày sinh thì không mũi nào bị từ chối vì lý do này.
  - số mũi không phải số nguyên từ 1 đến 999: "Số thứ tự mũi là số từ 1 đến 999."
- **Đổi ngày sinh về sau** có thể làm một mũi đã lưu nằm trước ngày sinh. Hồ sơ vẫn được lưu, mũi đó được giữ và vẫn hiện; gợi ý xếp các bệnh của mũi đó là ⚪ (F05.1). Muốn lưu lại mũi đó thì phải sửa ngày tiêm hoặc ngày sinh trước, và mũi đó xoá được.
- **Lưu và xoá.** Lưu xong, app quay về "Lịch sử tiêm" và báo "Đã lưu mũi tiêm." "Xoá mũi tiêm" trên biểu mẫu sửa hỏi "Xoá mũi tiêm này?" và ghi "Sau khi xoá không khôi phục được.", với hai nút "Xoá mũi tiêm" và "Huỷ", hoạt động như ở F01.4. Xoá xong: "Đã xoá mũi tiêm." Lỗi lưu trữ được báo như F01.2.
- **Bấm đúp và nhiều thẻ.** Bấm đúp "Lưu" chỉ lưu một mũi, lần bấm thứ hai không làm thay đổi gì trên trang tiếp theo, và biểu mẫu cho mũi kế tiếp để trống. Mọi biểu mẫu có "Lưu" bỏ qua lần gửi thứ hai khi lần đầu còn đang lưu, kể cả từ bàn phím: nếu không, lần lưu thứ hai của một mũi sẽ thấy mũi đã được lưu, không thấy dòng nào mới và thay các cảnh báo bằng "Đã lưu mũi tiêm." Bấm đúp "Sửa" hoặc "Thêm mũi tiêm" thì lần bấm thứ hai không làm thay đổi gì trong biểu mẫu vừa mở. Hai thẻ cùng thêm mũi vào một hồ sơ thì giữ cả hai. Mũi hoặc hồ sơ đã xoá ở thẻ khác không sống lại khi lưu một biểu mẫu còn đang mở của nó: biểu mẫu vẫn còn và nói thứ gì đã mất, "Chưa lưu được vì mũi tiêm này đã bị xoá." hoặc "Chưa lưu được vì hồ sơ này đã bị xoá."

**F04.5 "Tôi không nhớ lịch sử tiêm thời nhỏ"**
- Một lần chạm khi tạo hồ sơ (hoặc trong cài đặt hồ sơ): các mốc của mọi phác đồ có thuộc tính **giai đoạn = thơ ấu** (thuộc tính của phác đồ, admin nhập) có ngày đến hạn **trước thời điểm chọn lựa chọn này** được coi là "chưa rõ". Các mốc sau được tính bình thường — cùng mốc cắt với lựa chọn 1 của F03.6 (để các mốc tương lai của trẻ nhỏ không bị kẹt ở ⚪). Như lựa chọn 1, hồ sơ phải có thời điểm chọn lựa chọn này, được hiểu theo cùng cách (F03.6, F05.1). Mốc có các ngày được đối chiếu với phác đồ giai đoạn thơ ấu như một phiên bản sau (F05.1) cũng là mốc thơ ấu.
- Cờ này chỉ là **mặc định**: bệnh nào đã có mũi tiêm hoặc khai báo theo bệnh riêng thì dữ liệu riêng được ưu tiên (F04.6): lựa chọn 2 hoàn toàn không áp dụng cho bệnh đó, cũng như cho các phác đồ giai đoạn người lớn. Các bệnh chắc chắn đã quá tuổi thì vào khối "Không còn trong độ tuổi tiêm" (F05.11).
- Các mục này gom vào **một nhóm "Nên hỏi bác sĩ hoặc xét nghiệm"** (ví dụ xét nghiệm kháng thể viêm gan B), không hiển thị thành từng mục đỏ "quá hạn".
- Gợi ý ưu tiên những việc làm được ngay ở tuổi hiện tại (cúm hằng năm, nhắc uốn ván – bạch hầu, HPV nếu trong độ tuổi, zona / phế cầu theo tuổi, MMR & thuỷ đậu trước khi mang thai…).

**F04.6 Ghi nhận theo bệnh (sau khi hỏi bác sĩ)**

Khai báo theo bệnh có **hai loại**, với thứ tự ưu tiên khác nhau:
- **Khai báo về lịch sử** — "chưa rõ" (F04.2 mức 5) và "đã xác nhận chưa tiêm" (nút nhanh F03.6). Chúng mô tả lịch sử tiêm: mũi tiêm của bệnh được ưu tiên hơn chúng, còn chúng được ưu tiên hơn tình trạng lịch sử của hồ sơ (F03.6, F04.5).
- **Khai báo ghi nhận** — bốn ghi nhận trong bảng dưới. Khi còn hiệu lực, chúng **thắng cả khi đã có mũi tiêm** và chuyển bệnh vào khối "Đã ghi nhận" (F05.11 tầng 2).

| Ghi nhận | Hệ quả |
|---|---|
| Đã có miễn dịch (xét nghiệm / đã mắc) | Chuyển vào khối "Đã ghi nhận"; **không chọn được** cho bệnh có quy tắc nhắc lại định kỳ (uốn ván, cúm…), bất kể thời gian hiệu lực của quy tắc, kể cả khi đã có mũi tiêm |
| Bác sĩ khuyên không tiêm | Chuyển vào khối "Đã ghi nhận" |
| Hoãn đến [ngày] | Chuyển vào khối "Đã ghi nhận". Ngày được chọn phải sau hôm nay. Tới ngày đó, ghi nhận hết hiệu lực và mục **tự quay lại** nhóm do bộ máy tính, kèm banner trong app (F08.1) |
| Tôi chọn không tiêm lúc này | Chuyển vào khối "Đã ghi nhận"; **hỏi lại sau 12 tháng** (qua trung tâm thông báo). Mục ở lại khối cho tới khi user trả lời lần hỏi lại; không tự quay lại |
- Mục đã ghi nhận không gửi email, không tính vào mức độ cần chú ý.
- Huỷ ghi nhận được bất cứ lúc nào → mục quay lại nhóm theo bộ máy gợi ý.
- Mỗi hồ sơ lưu một khai báo cho mỗi bệnh (DiseaseDeclaration, §5). Máy chủ ghi thời điểm tạo và trả về ngày theo giờ Việt Nam. Khi thay khai báo bằng cùng loại, thời điểm đó và mốc cắt của mức 5 được giữ nguyên. Khi đổi loại, máy chủ ghi thời điểm mới. Với khách, thiết bị ghi ngày đó (ngày theo giờ Việt Nam) theo cùng quy tắc.
- Nút nhanh (F03.6) lưu "Chưa tiêm mũi nào" và "Không nhớ đã tiêm hay chưa" cho người lớn, theo cùng các quy tắc và thêm một quy tắc: câu hỏi phải còn đứng.
- Cho đến khi có F08.1, không ai được nhắc hay được hỏi lại: cả vào ngày hoãn đến, lẫn 12 tháng sau "Tôi chọn không tiêm lúc này". Biểu mẫu nói rõ điều này.

**Trang của một bệnh.** Khách ghi cả sáu loại khai báo trên một trang riêng, ở `/ho-so/:id/benh/:disease`, mở bằng link trên mục (F05.14). Trang không cần tick miễn trừ, như các trang hồ sơ và mũi tiêm (F02.2). Chỉ khi miễn trừ đã được chấp nhận, trang mới khởi động bộ máy, cho lần lưu của nó (F05.14). Từ trên xuống:
1. Tiêu đề "Ghi nhận về một bệnh", bên dưới là biệt danh của hồ sơ và tên bệnh.
2. "Nếu có mũi đã tiêm mà chưa nhập, hãy thêm mũi tiêm." kèm link "Thêm mũi tiêm".
3. Một nhóm nút radio, mỗi nút có dòng của nó bên dưới, và "Lưu", "Huỷ".

| Lựa chọn | Dòng bên dưới |
|---|---|
| "Chưa tiêm mũi nào" | "Gợi ý tính như chưa tiêm mũi nào phòng bệnh này, nên có thể hiện là quá hạn." |
| "Không nhớ đã tiêm hay chưa" | "Mũi đến hạn trước khi ghi nhận không còn hiện là quá hạn, và các mũi sau có thể không hiện. Hãy hỏi bác sĩ, hoặc thêm mũi tiêm khi tìm được sổ tiêm." |
| "Đã có miễn dịch (xét nghiệm / đã mắc)" | "Bệnh này không còn hiện là đến hạn hay quá hạn, cho đến khi bạn xoá ghi nhận." |
| "Bác sĩ khuyên không tiêm" | như trên |
| "Hoãn đến một ngày" | "Bệnh này không còn hiện là đến hạn hay quá hạn cho đến ngày đó. Khi đó VaxBook tính lại nhưng không nhắc bạn, và có thể đã quá độ tuổi tiêm. Hãy hỏi bác sĩ trước khi hoãn." |
| "Tôi chọn không tiêm lúc này" | câu như ở miễn dịch, rồi "VaxBook không hỏi lại. Một số vaccine có giới hạn tuổi tiêm, nên hãy hỏi bác sĩ." |
| "Xoá ghi nhận này", chỉ khi đã có ghi nhận | "Gợi ý cho bệnh này tính như khi chưa ghi nhận gì, nên có thể hiện là quá hạn." |

- Ghi nhận đã lưu được chọn sẵn; chưa có thì không chọn gì. Với "Hoãn đến một ngày", biểu mẫu có "Hoãn đến ngày" gồm các ô ngày, tháng, năm, ngay bên dưới lựa chọn đó.
- **Bệnh có những lựa chọn nào** suy ra từ bộ quy tắc và hồ sơ, và link (F05.14) cùng biểu mẫu theo cùng một quy tắc:
  - Bệnh chỉ thông tin (`scheduling` là `infoOnly` hoặc `pregnancyInfoOnly`) không có lựa chọn nào. Bộ máy không bao giờ dùng ghi nhận trên loại thứ nhất, và trên loại thứ hai chỉ dùng trong thai kỳ.
  - Bệnh có quy tắc nhắc lại định kỳ, bất kể thời gian hiệu lực, không có "Đã có miễn dịch".
  - Bệnh đã có bản ghi mũi tiêm không có "Chưa tiêm mũi nào" và "Không nhớ đã tiêm hay chưa". Bên cạnh một mũi tiêm, cả hai không có tác dụng riêng, nhưng vẫn tắt "Chưa nhập" (F03.6) của bệnh đó, nên một mũi chưa nhập có thể hiện là quá hạn. API tài khoản vẫn nhận; chỉ web app không đưa ra.
- Ghi nhận đã lưu luôn hiện và luôn xoá được: cả loại không còn được đưa ra, ghi nhận của bệnh mà bộ quy tắc không có, và khi không có danh sách bệnh. Ghi nhận đã lưu mà không được đưa ra vẫn là một lựa chọn, không có dòng bên dưới. Trên bệnh không có lựa chọn nào, "Xoá ghi nhận này" không có dòng.
- **Mỗi bệnh một ghi nhận.** Lưu là thay ghi nhận đã có, và biểu mẫu nói trước điều đó. Hồ sơ không giữ lại dấu vết của ghi nhận cũ, nên sau khi hết hạn hoặc bị xoá, app nói gợi ý tính như khi chưa ghi nhận gì. Câu đó đúng dù trước đó có ghi nhận hay không.
- **Ngày của ghi nhận** là `createdAt`. Cùng loại thì giữ ngày, cả khi chỉ đổi ngày hoãn đến; loại khác thì lấy hôm nay theo giờ Việt Nam. Muốn "Không nhớ" có ngày mới thì xoá rồi ghi lại.
- **Ngày hoãn đến** phải sau hôm nay theo giờ Việt Nam, và muộn nhất là trong năm 2199, năm cuối bộ máy nhận. Không có giới hạn nào khác, như máy chủ. Dòng thông báo và mục gợi ý nêu ngày đó, nên gõ nhầm năm là thấy được. Ngày không hiện trên biểu mẫu thì không lưu và không kiểm tra. Lưu bị từ chối thì giữ nội dung đã gõ, nói bằng chữ cần làm gì và đưa focus tới ô sai đầu tiên.
- **Sau "Lưu" hoặc "Huỷ"** app đi tới trang gợi ý của hồ sơ (F05.14).
- **Việc tự động thoát.** Lưu "Không nhớ đã tiêm hay chưa" hoặc "Chưa tiêm mũi nào" có thể đưa hồ sơ ra khỏi "Chưa nhập xong", và khi đó dòng trạng thái nói rõ (F03.6). Lưu một trong bốn khai báo ghi nhận, hay "Xoá ghi nhận này", thì không bao giờ.
- **Khi không có danh sách bệnh**, trang báo như biểu mẫu mũi tiêm (F04.1), kèm "Thử lại". Cho đến khi có danh sách, chỉ chọn được ghi nhận đã lưu và "Xoá ghi nhận này", và đổi được ngày của một ghi nhận hoãn đã lưu; chưa có ghi nhận nào thì không có lựa chọn và không có "Lưu". Khi đó ghi nhận hoãn và "Xoá ghi nhận này" vẫn có dòng bên dưới. Ghi nhận khác đã lưu thì không có, vì tác dụng của nó tuỳ theo bệnh.
- **Không có gì để hiện:** khi đã có danh sách, địa chỉ của một bệnh không tồn tại hoặc chỉ thông tin mà không có ghi nhận nào thì ra trang không tìm thấy.
- Danh sách lấy từ bộ quy tắc hiện hành, như tên bệnh trên biểu mẫu mũi tiêm. Bản sao của trang có thể cũ hơn bản của bộ máy. Với gợi ý, trường hợp xấu nhất là một "Đã có miễn dịch" mà bộ máy bỏ qua, và khi đó mục gợi ý nói rõ (F05.13). Bệnh mà chỉ bộ quy tắc mới hơn tính lịch thì ra trang không tìm thấy cho đến khi người dùng tải lại.
- **Nhiều thẻ.** Lưu hoặc xoá một ghi nhận chỉ đổi ghi nhận của bệnh đó và giữ nguyên mũi tiêm cùng tình trạng mang thai; lưu mũi tiêm và mang thai cũng giữ nguyên ghi nhận. Hai thẻ ghi hai bệnh khác nhau thì giữ cả hai; cùng một bệnh thì lần lưu sau cùng được tính, như tình trạng mang thai. "Không nhớ" hoặc "Chưa tiêm mũi nào" mới bị từ chối khi lúc lưu bệnh đã có mũi tiêm; lưu lại đúng loại đang lưu thì không bị. Máy chủ không kiểm tra điều này, nên đây là quy tắc của web app. Xoá một ghi nhận đã mất không phải lỗi. Hồ sơ đã bị xoá không quay lại. Bấm đúp vào link hay vào "Lưu" không đổi gì ngoài một lần lưu.

| Khi nào | Câu |
|---|---|
| đã có ghi nhận, phía trên các lựa chọn | "Mỗi bệnh chỉ có một ghi nhận. Ghi nhận mới thay thế ghi nhận cũ. Khi ghi nhận mới hết hạn hoặc bị xoá, ghi nhận cũ không trở lại." |
| bệnh có quy tắc nhắc lại | "Bệnh này có thể cần mũi nhắc lại, nên không ghi được “Đã có miễn dịch”." Đúng cả với quy tắc đã hết hiệu lực hoặc chưa bắt đầu |
| bệnh đã có bản ghi mũi tiêm | "Bệnh này đã có mũi tiêm trong “Lịch sử tiêm”, nên không ghi được “Chưa tiêm mũi nào” và “Không nhớ đã tiêm hay chưa”." |
| bệnh chỉ thông tin, đã có ghi nhận | "VaxBook không tính lịch cho bệnh này, nên không ghi thêm được gì." Câu này không nói ghi nhận không được dùng: trong thai kỳ, bộ máy có dùng ghi nhận trên bệnh `pregnancyInfoOnly` |
| bộ quy tắc không có bệnh, đã có ghi nhận | "Không còn trong danh mục" làm tên, rồi "Ghi nhận này không được dùng cho gợi ý nào." |
| chưa chọn gì | "Hãy chọn một mục." |
| ngày để trống hoặc điền dở | "Hãy nhập đủ ngày, tháng, năm." |
| ngày không có thật; năm không đủ 4 chữ số, hoặc trước 1900 | như trang mang thai (F05.7): "Ngày này không có thật. Hãy kiểm tra lại."; "Năm cần đủ 4 chữ số, từ 1900 trở đi." |
| ngày là hôm nay hoặc trước đó, hoặc sau 2199 | "Ngày hoãn phải sau hôm nay và trước năm 2200." |
| đã lưu | "Đã lưu ghi nhận về Sởi."; với ghi nhận hoãn: "Đã lưu ghi nhận về Sởi: hoãn đến 01/03/2027." |
| như trên, với một khai báo ghi nhận mà bệnh đưa ra | thêm "Bệnh này nằm trong nhóm “Đã ghi nhận” ở phần cuối trang gợi ý." |
| khai báo về lịch sử mới, nhưng thẻ khác vừa thêm một mũi tiêm | "Chưa lưu được vì bệnh này đã có mũi tiêm trong “Lịch sử tiêm”." |
| đã xoá | "Đã xoá ghi nhận về Sởi. Gợi ý cho bệnh này tính như khi chưa ghi nhận gì." Với bệnh không có lựa chọn nào thì chỉ câu đầu |
| đã lưu hoặc đã xoá mà không nêu tên, vì thiếu danh sách hoặc thiếu bệnh | "Đã lưu ghi nhận.", "Đã xoá ghi nhận." |
| hồ sơ đã bị xoá, lỗi lưu trữ | các câu của biểu mẫu mang thai (F01.2, F01.4) |

### F05 — Bộ máy gợi ý

**F05.1 Đầu vào**
Tuổi (từ ngày sinh với độ chính xác tương ứng), giới tính, lịch sử tiêm (kèm độ chính xác), sản phẩm đã dùng, khai báo theo bệnh của hồ sơ, cờ mang thai / dự định mang thai, tình trạng lịch sử của hồ sơ và thời điểm chọn (F03.6), **phiên bản bộ quy tắc** đang xuất bản.
- **Mũi kế tiếp** được tính theo quy tắc và nhãn TCMR **có hiệu lực tại ngày tính toán** (hôm nay). Một phác đồ hoặc quy tắc có hiệu lực từ ngày bắt đầu cho tới trước ngày kết thúc của nó. Khi một phiên bản sau của phác đồ của bệnh bắt đầu vào hoặc trước ngày quá hạn của mũi kế tiếp, các ngày hiển thị cũng phải thoả phiên bản đó vào mọi ngày nó có hiệu lực: ngày sớm nhất được phép là ngày đầu tiên mà từ đó mọi ngày tới ngày quá hạn đều thoả các mức tối thiểu của phác đồ có hiệu lực vào ngày đó, và chỉ liệt kê các sản phẩm mà phiên bản sau cũng cung cấp. Khi phiên bản sau không thống nhất với mũi kế tiếp của hôm nay, các ngày đã gộp vượt một tuổi tối đa, không còn sản phẩm nào được cả hai cung cấp, hoặc chỉ phiên bản sau cung cấp sản phẩm → ⚪ "Khuyến cáo sắp thay đổi — hỏi bác sĩ" (lý do `RULE_CHANGE_PENDING`). Mũi nhắc lại định kỳ cũng được kiểm tra như vậy: mỗi phiên bản sau của quy tắc của bệnh bắt đầu vào hoặc trước ngày quá hạn của mũi nhắc lại phải cho cùng số thứ tự mũi và cùng các ngày, nếu không → cùng trạng thái ⚪ `RULE_CHANGE_PENDING` (F05.12). Một phiên bản sau, bắt đầu vào hoặc trước ngày quá hạn của mũi kế tiếp, mà quy tắc mũi bổ sung được phép của nó chia các mũi thành mũi bổ sung, mũi có thể bổ sung và mũi được tính khác với quy tắc hôm nay cũng cho trạng thái ⚪ này (F05.2). Mũi đã ghi được kiểm tra theo quy tắc có hiệu lực tại ngày tiêm **hoặc** quy tắc có hiệu lực hôm nay (F05.10); quy tắc mũi bổ sung được phép hoặc quy tắc cùng sản phẩm cũng áp dụng cho một mũi khi có hiệu lực vào ngày tiêm của mũi đó hoặc hôm nay (F05.2).
- Bệnh được tính lịch mà **không có phác đồ nào có hiệu lực** tại ngày tính toán → ⚪ `NO_SERIES_IN_EFFECT`; không bao giờ bị bỏ qua lặng lẽ, kể cả khi các mũi của bệnh đã đủ một phác đồ nay đã hết hiệu lực.
- **Kiểm tra dữ liệu đầu vào** là một bước tách khỏi việc tính toán; server và việc nhập dữ liệu khách chạy bước này trước khi tính. Bộ máy không bao giờ tự ép kiểu giá trị: ngày tiêm không đọc được → ⚪ `INVALID_DATE` cho các bệnh của bản ghi đó, và tương tự, mỗi trường hợp với lý do riêng: ngày tiêm ngoài phạm vi (`OUT_OF_RANGE`), sau hôm nay (`DATE_IN_FUTURE`) hoặc trước ngày sinh (`DATE_BEFORE_BIRTH`), ngày tiêm mức 4 mà có giá trị (`UNEXPECTED_VALUE`), hoặc sản phẩm không có trong phiên bản bộ quy tắc (`UNKNOWN_PRODUCT`). Ngày chỉ có tháng/năm hoặc chỉ có năm chỉ bị coi là sau hôm nay hoặc trước ngày sinh khi cả kỳ đó như vậy. ⚪ này là ⚪ do dữ liệu (F05.11 tầng 7), nên các tầng 1–5 vẫn thắng nó; bản ghi như vậy vẫn bị chặn lưu (F04.4), nhưng dữ liệu đã lưu vẫn có thể rơi vào trạng thái này (ngày sinh bị sửa, đồng hồ thiết bị, nhập dữ liệu khách) và không được làm trống cả hồ sơ. Ngày sinh không hợp lệ, hoặc tình trạng lịch sử "Chưa nhập xong" hay "Không nhớ lịch sử thời nhỏ" mà không có thời điểm chọn, là lỗi đầu vào và không tạo đánh giá nào.

**F05.2 Các loại quy tắc cần hỗ trợ** (rút ra từ sổ VNVC và nghiên cứu)
| Loại | Ví dụ |
|---|---|
| Phác đồ chuẩn theo mốc tuổi | Viêm gan B sơ sinh trong 24h; 6in1 lúc 2-3-4 tháng |
| **Phác đồ thay thế** cho cùng bệnh (các phương án thay thế trong một phác đồ; mọi phương án phải có cùng số mũi) | 2-3-4 tháng hoặc 2-4-6 tháng (các ô có dấu `*` trong sổ) |
| **Phác đồ theo sản phẩm × tuổi bắt đầu** (bắt buộc có tuổi bắt đầu khi một cặp (bệnh, sản phẩm) có nhiều hơn một phác đồ) | Rotarix 2 liều / RotaTeq 3 liều; Gardasil 9: 9–14 tuổi 2 mũi, 15–45 tuổi 3 mũi |
| Tuổi tối thiểu / tuổi tối đa bắt đầu / tuổi tối đa hoàn thành | Rota phải xong trước 24 hoặc 32 tuần tuỳ sản phẩm; Hib không cần sau 5 tuổi |
| Khoảng cách tối thiểu giữa các mũi (tính từ mũi trước, và tuỳ chọn tính từ mũi đầu) | MMR 2 mũi cách ≥ 1 tháng |
| **Tiêm bù** ("nếu chưa tiêm") theo tuổi | Viêm gan A 2 mũi nếu chưa tiêm. Một phác đồ có thể đặt **tuổi tiêm bù** tuỳ chọn (`catchUpAfterAge`): khi F (F05.4b: ngày muộn hơn giữa hôm nay và ngày sớm nhất được phép tiêm mũi kế tiếp) rơi vào hoặc sau tuổi đó → ⚪ `CATCH_UP_ASK_DOCTOR` "Lịch tiêm bù — hỏi bác sĩ" (lời nhẹ hơn khi ngày sinh không đầy đủ, F05.5) thay cho mọi mũi kế tiếp đã lên lịch (🔴, 🟠, 🟡, ✅ "Đang theo phác đồ" hoặc "Chưa tới lịch tiêm"). Khi có phiên bản quy tắc sau (F05.1), F dùng ngày sớm nhất sau khi gộp, và một mục không bao giờ hiện cùng lúc `CATCH_UP_ASK_DOCTOR` và `RULE_CHANGE_PENDING`. Khi ngày sinh không đầy đủ, mũi kế tiếp chỉ quá tuổi tiêm bù ở một số ngày sinh có thể → ⚪ "Nhập ngày sinh đầy đủ". Số mũi giảm theo tuổi lúc tiêm mũi hiện tại chưa được mô hình hoá trong MVP |
| **Nhắc lại định kỳ** | Cúm mỗi năm; uốn ván 5–10 năm; viêm não Nhật Bản, thương hàn 3 năm. Mỗi quy tắc ghi rõ khoảng nhắc tính theo "số tháng từ mũi trước" hay "theo mùa", và hành vi khi mũi cuối không rõ — ở mức 4, hoặc phác đồ là ⚪ do lịch sử mà không có mũi nào có ngày ("coi như đến hạn" hoặc "⚪ hỏi bác sĩ"), admin nhập kèm nguồn; không có nguồn thì mặc định ⚪. Cách tính: F05.12 |
| **Mũi bổ sung được phép** | Viêm gan B sơ sinh đơn giá không làm đổi phác đồ 6in1. Một mũi chỉ được tách ra làm mũi bổ sung khi **chắc chắn** tiêm trước giới hạn tuổi của quy tắc, với mọi ngày sinh và ngày tiêm có thể. Quy tắc áp dụng cho một mũi khi có hiệu lực vào ngày tiêm của mũi đó hoặc hôm nay, nên quy tắc đã hết hiệu lực vẫn tách ra các mũi đã tiêm trong thời gian nó có hiệu lực; mũi không có ngày tiêm được xét theo quy tắc có hiệu lực vào một ngày nào đó không sau hôm nay và, khi biết ngày sinh, không trước ngày sinh sớm nhất có thể. Mũi có thể là hoặc không là mũi bổ sung (không có ngày tiêm, không có ngày sinh, khoảng ngày tiêm vắt qua giới hạn, hoặc khoảng ngày tiêm chỉ nằm một phần trong thời gian hiệu lực của một quy tắc không có hiệu lực hôm nay; mũi không rõ sản phẩm đối với bệnh không bao giờ chắc chắn là mũi bổ sung, nên là mũi có thể bổ sung khi có thể tiêm trước giới hạn, và được tính như mọi mũi khác khi chắc chắn tiêm sau giới hạn) được tính theo cả hai cách, tính vào phác đồ và tách ra: nếu hai cách khác nhau về việc đủ phác đồ, số thứ tự mũi kế tiếp, quá tuổi, nhóm, khối hoặc các ngày của mũi kế tiếp → ⚪ "{mũi}: bổ sung ngày tiêm, tên vaccine của mũi này hoặc ngày sinh để tính lịch" (lý do `DOSE_POSSIBLY_EXTRA`); nếu không, hiển thị kết quả khi tính mũi đó vào phác đồ. Một chuỗi dùng cho mọi trường hợp: ngày tiêm, tên vaccine của mũi đó hoặc ngày sinh sẽ giải quyết, ứng dụng không cần phân biệt trường hợp |
| **Yêu cầu cùng sản phẩm** (quy tắc đặc biệt cấp bệnh, kèm trích dẫn) | Rota: nên hoàn tất bằng cùng một sản phẩm (F04.3). Quy tắc áp dụng khi có hiệu lực hôm nay hoặc vào một ngày có thể của một mũi có sản phẩm đã biết |
| **Trước mang thai** | MMR, thuỷ đậu nên tiêm trước khi mang thai ít nhất 3 tháng |
| **Chỉ thông tin** (không tính lịch; là thuộc tính của bệnh, không phải một quy tắc) | Dại (theo phơi nhiễm / nguy cơ), tả |

- Phác đồ đang dở: **tiếp tục, không bắt đầu lại** (theo WHO Table 3 — xem tài liệu nghiên cứu).
- Các thông số dung sai, khoảng đệm quá hạn… là **trường của quy tắc**, admin nhập kèm nguồn; không có nguồn thì mặc định 0.
- **Hằng số hiển thị** — 7 ngày ân hạn trước khi quá hạn (F05.4), ngưỡng 30 ngày và 6 tháng của các nhóm (F05.4), ghi chú "sau sinh" kéo dài 3 tháng và khoảng nhìn lại 3 tháng của `LIVE_VACCINE_BEFORE_PREGNANCY` cùng mốc 10 tháng trước ngày dự sinh dùng để tính khoảng đó (F05.7), và tuổi người lớn 18 tuổi cho nút nhanh và cho mũi nhắc lại sau lịch sử không rõ (F03.6, F05.12) — là hằng số của bộ máy, không phải quy tắc y khoa; yêu cầu trích nguồn của P2 không áp dụng cho chúng.
- **Kiểm tra bộ quy tắc** (chạy trên mọi changeset): mọi phương án thay thế trong một phác đồ có cùng số mũi — các phương án có số mũi khác nhau chỉ được nhập thành các phác đồ riêng, khác nhau về sản phẩm hoặc về khoảng tuổi bắt đầu không chồng lấn; nếu không, admin chọn một phương án (kèm trích dẫn) hoặc bệnh không được tính lịch. Có tuổi bắt đầu khi một cặp (bệnh, sản phẩm) có nhiều hơn một phác đồ; các kiểm tra về tuổi bắt đầu chỉ áp dụng giữa các phác đồ có thời gian hiệu lực chồng lấn. Phác đồ có nhóm tuổi bắt đầu nằm trên một nhóm khác của cùng cặp (bệnh, sản phẩm) bị từ chối nếu tuổi tối thiểu của mũi 1 trong bất kỳ phương án nào có thể muộn hơn tuổi bắt đầu của phác đồ, bất kể thời gian hiệu lực. Phác đồ cũng bị từ chối nếu tuổi tối thiểu đó có thể muộn hơn cận trên của một nhóm phía dưới có thời gian hiệu lực chồng lấn, trừ khi có một nhóm phía dưới với cận trên chắc chắn bằng hoặc sau tuổi tối thiểu đó và có hiệu lực vào mọi ngày chung của hai khoảng hiệu lực (`FIRST_DOSE_MIN_AGE_ABOVE_REACH`). Kiểm tra này bảo đảm mũi 1 tiêm vào ngày hiển thị đáp ứng tuổi tối thiểu của nhóm xét mũi đó. Phác đồ có tuổi tối đa chắc chắn không sau tuổi tối thiểu thì không bao giờ bắt đầu được và bị từ chối; khi điều này chỉ đúng với một số độ dài tháng, hiện cảnh báo. Mỗi bệnh có tối đa một quy tắc nhắc lại định kỳ, và tối đa một quy tắc trước mang thai, có hiệu lực vào bất kỳ ngày nào. Quy tắc nhắc lại không được có hiệu lực vào ngày phác đồ cơ bản của nó không có hiệu lực (bị từ chối, `AFTER_SERIES_NOT_IN_EFFECT`). Quy tắc mũi bổ sung bị từ chối khi có phác đồ cùng hiệu lực vào một ngày có thể hiển thị một sản phẩm của quy tắc cho một mũi ở độ tuổi mà quy tắc vẫn có thể tách mũi đó ra (`EXTRA_DOSE_PRODUCT_OFFERED_BEFORE_MAX_AGE`), để mũi dùng sản phẩm hiển thị và tiêm vào ngày hiển thị khi quy tắc có hiệu lực không bao giờ bị tách ra. Phác đồ hoặc quy tắc của bệnh chỉ thông tin, hoặc của bệnh chỉ thông tin trong thai kỳ, bị từ chối; thuộc tính "được cân nhắc trong thai kỳ" bị từ chối với bệnh chỉ thông tin trong thai kỳ, và được phép với bệnh chỉ thông tin. Cảnh báo (gợi ý khi soạn quy tắc): quy tắc nhắc lại, mũi bổ sung hoặc cùng sản phẩm có ngày kết thúc (`RULE_VALIDITY_BOUNDED`; quy tắc thay thế cho ngày nhắc lại khác làm mỗi mũi nhắc lại có ngày quá hạn chạm tới ngày kết thúc thành ⚪ cho tới ngày đó, F05.12), nhóm tuổi bắt đầu có ngày đến hạn hoặc ngày quá hạn của mũi 1 có thể rơi vào nhóm phía trên trong khi nhóm đó có tuổi tối đa riêng (`DUE_PAST_BRACKET_MAX`; bộ máy gợi ý giới hạn ngày đó tại hạn chót của nhóm phía trên khi hạn chót đó sẽ từ chối ngày này, F05.4b), và quy tắc trước mang thai cho bệnh không có sản phẩm vaccine sống (`PRE_PREGNANCY_NO_LIVE_PRODUCT`). Hiện cảnh báo khi một changeset kết thúc phác đồ cuối cùng của một bệnh được tính lịch. Admin thấy các lỗi này với thông điệp ở F11.4.

**F05.3 Gợi ý theo bệnh hay theo sản phẩm (lai)**
- Phác đồ được tính **theo từng bệnh**; mỗi mũi phối hợp được tính là một mũi cho từng bệnh mà nó phòng. Phác đồ của sản phẩm X chỉ quyết định các thuộc tính riêng của X (số mũi, khoảng cách, tuổi tối đa).
- Chưa tiêm mũi nào → gợi ý theo **bệnh**, liệt kê các sản phẩm phù hợp với tuổi (với hồ sơ đang mang thai, không gồm vaccine sống — F05.7); phác đồ của các sản phẩm đã ngừng chỉ được dùng khi không còn phác đồ nào khác. Khi ngày sinh là một khoảng, mỗi đầu khoảng dùng nhóm tuổi bắt đầu có hiệu lực tại đầu đó (F05.5).
- Đã tiêm mũi đầu bằng sản phẩm X → các mũi sau tính theo **thuộc tính phác đồ của X**.
- **"Phác đồ an toàn nhất"** — áp dụng khi các mũi của một bệnh dùng sản phẩm khác nhau, hoặc có mũi không rõ sản phẩm / sản phẩm ngoài danh mục (mũi ngầm định được tính là mũi không rõ sản phẩm, và mũi có sản phẩm không liệt kê bệnh đó cũng vậy). **Các sản phẩm khả dĩ** là các sản phẩm trong danh mục, kể cả sản phẩm đã ngừng (xoá mềm) — chúng vẫn nằm trong phiên bản bộ quy tắc cùng các phác đồ của mình và được tính như không rõ sản phẩm (F11.3). Lấy theo từng chiều trong các phác đồ ứng viên: số mũi = **lớn nhất**; khoảng cách tối thiểu = **dài nhất**; tuổi tối thiểu = **muộn nhất**; tuổi tối đa = **L nhỏ nhất** (tuổi tối đa hoàn thành − 1 ngày, tính ở đầu già của khoảng ngày sinh) trong các ứng viên còn cần mũi đó, từ đó suy ra hạn chót (F05.4b).
- **Tuổi tối đa không thống nhất**: nếu các ứng viên có tuổi tối đa khác nhau và cho kết luận khác nhau → ⚪ Chưa rõ, không báo quá tuổi (P1). Lý do tuỳ theo sản phẩm của các mũi:
  - có mũi không rõ sản phẩm (kể cả sản phẩm trong danh mục không liệt kê bệnh đó) → `CHECK_PRODUCT_NAME` "Kiểm tra tên vaccine trong sổ tiêm";
  - mọi mũi đều có tên sản phẩm (trong danh mục, đã ngừng, hoặc tên tự do) → `MIXED_PRODUCTS` "Chưa rõ áp dụng lịch của loại vaccine nào cho các mũi đã tiêm — hỏi bác sĩ". Chỉ một sản phẩm đã ngừng hoặc một tên tự do cũng đủ, nên câu chữ không nói là đã dùng nhiều loại.
- **Sản phẩm ngoài danh mục**: khi phác đồ đã đủ theo phác đồ an toàn nhất trên các sản phẩm trong danh mục → ✅ kèm nhãn ước lượng và "Chưa đối chiếu được tên vaccine đã nhập với danh mục — hỏi bác sĩ đã đủ mũi chưa" (lý do `PRODUCT_NOT_IN_CATALOG`).
- **Thứ tự gộp** các ngày: (1) trong từng phác đồ ứng viên, gộp các phương án thay thế (F05.4); (2) giữa các phác đồ ứng viên, ngày sớm nhất được phép, ngày đến hạn và ngày quá hạn mỗi ngày lấy giá trị **muộn nhất**, và giữa các phiên bản quy tắc sau, ngày sớm nhất được phép theo F05.1; (3) sau đó áp dụng giới hạn tuổi tối đa (F05.4b). Ghi chú "Có nhiều lịch tiêm cho mũi này — hỏi bác sĩ" (`ALTERNATIVE_PLANS`) được đưa ra một lần cho mỗi phác đồ ứng viên ở số thứ tự mũi kế tiếp còn từ hai phương án thay thế trở lên (F05.4b); với hồ sơ đang mang thai, không đưa ra cho phác đồ có sản phẩm là vaccine sống (F05.7).
- Phần giải thích phác đồ an toàn nhất ghi "Mỗi loại vaccine có thể có lịch riêng. VaxBook tính theo hướng an toàn nhất: nhiều mũi nhất, khoảng cách dài nhất. Đã so các lịch: A, B, lịch chung". A và B là sản phẩm của các phác đồ ứng viên, phác đồ không gắn sản phẩm là "lịch chung". Mỗi tên chỉ hiện một lần; khi có ít hơn hai tên khác nhau thì bỏ câu cuối.

**F05.4 Nhóm kết quả**

Định nghĩa ngày cho mỗi mũi kế tiếp:
- **Ngày sớm nhất được phép** = ngày thoả tuổi tối thiểu và các khoảng cách tối thiểu.
- **Ngày đến hạn** = max(ngày sớm nhất được phép, mốc khuyến cáo), sau đó không vượt quá hạn chót khi mũi vẫn còn tiêm kịp, tức max(hôm nay, ngày sớm nhất được phép) không sau hạn chót (F05.4b).
- **Ngày quá hạn** = ngày đến hạn + **max(khoảng đệm, 7 ngày)**; khoảng đệm là trường của quy tắc (mặc định 0). 7 ngày là hằng số hiển thị của bộ máy (F05.2), khớp với email "Bạn đã tiêm chưa?" vào ngày thứ 7 sau ngày đến hạn (F08); khoảng đệm có nguồn dài hơn 7 ngày vẫn được ưu tiên. Mũi bị giới hạn bởi tuổi tối đa thì ngày quá hạn cũng bị giới hạn (F05.4b). Mũi nhắc lại theo mùa dùng ngày cuối của khung mùa thay thế (F05.12).

| Nhóm | Điều kiện |
|---|---|
| 🔴 Quá hạn / cần tiêm bù | Hôm nay ≥ ngày quá hạn **và chắc chắn** còn trong tuổi được tiêm. **Không bao giờ** áp dụng cho mũi bị giới hạn bởi tuổi tối đa (F05.4b), mũi nhắc lại theo mùa, hoặc mũi nhắc lại hiện là đến hạn sau một mũi cuối không rõ (F05.12) |
| 🟠 Đến hạn | Hôm nay ≥ ngày sớm nhất được phép, ngày đến hạn ≤ hôm nay + 30 ngày, và hôm nay < ngày quá hạn. Vì vậy đúng ngày đến hạn mũi là 🟠, và từ ngày đến hạn + 7 ngày (với khoảng đệm ≤ 7) là 🔴. Mũi bị giới hạn bởi tuổi tối đa giữ 🟠 tới hạn chót, kèm "Hạn chót DD/MM/YYYY" (F05.4b) |
| 🟡 Sắp tới | Ngày đến hạn trong (hôm nay + 30 ngày, hôm nay + 6 tháng], **hoặc** hôm nay < ngày sớm nhất được phép và ngày đến hạn ≤ hôm nay + 30 ngày |
| ⚪ Chưa rõ | Thiếu dữ liệu để kết luận, ví dụ: hai đầu khoảng ngày sinh cho kết quả khác nhau theo cách có ý nghĩa (F05.5); các sản phẩm ứng viên không thống nhất (F05.3); mũi có thể không hợp lệ, trừ khi khối quá tuổi thắng (F05.10); mũi gần nhất ở mức 4 và bệnh không chắc chắn đã quá tuổi (F04.2); không có ngày sinh khi giới hạn tuổi có ý nghĩa (F05.5). Lý do nào hiển thị, và trạng thái nào bị che, theo F05.11. Có nhóm con "Nên hỏi bác sĩ hoặc xét nghiệm" |
| ✅ Đã hoàn thành | Đủ phác đồ (và chưa đến kỳ nhắc), kể cả phác đồ đủ theo các sản phẩm trong danh mục khi có mũi dùng sản phẩm ngoài danh mục (nhãn ước lượng, F05.3). Phác đồ đang theo **đã có ít nhất một mũi** mà mũi kế tiếp còn **hơn 6 tháng** cũng nằm ở đây, với nhãn "Đang theo phác đồ — mũi tiếp dự kiến MM/YYYY". Phác đồ đã đủ mà mũi nhắc lại còn cách hơn 6 tháng cũng ở đây, với "Mũi nhắc lại dự kiến MM/YYYY": "Đang theo phác đồ" chỉ dành cho phác đồ đang dở |

Khi **chưa tiêm mũi nào** và ngày đến hạn của mũi 1 còn hơn 6 tháng sau hôm nay, mũi đó vào khối "Chưa tới lịch tiêm" (F05.4a), không vào ✅; theo thời gian nó chuyển sang 🟡 rồi 🟠.

Mỗi mũi kế tiếp thuộc **đúng một** nhóm ở bảng trên hoặc một khối ở F05.4a; khi nhiều trạng thái cùng áp dụng, thứ tự ưu tiên ở F05.11 quyết định.

**F05.4a Khối ngoài 5 nhóm** (thu gọn, nhưng mở sẵn khi có mục mang ghi chú vaccine sống (F05.7); ở cuối trang, **không tô đỏ**, không email, không tính mức độ cần chú ý)
| Khối | Nội dung |
|---|---|
| Chưa tới lịch tiêm | Chưa tiêm mũi nào và ngày đến hạn của mũi 1 còn **hơn 6 tháng** sau hôm nay. Nhãn mục: "Chưa tới tuổi tiêm — dự kiến MM/YYYY" khi hôm nay < ngày sớm nhất được phép; ngược lại "Theo lịch khuyến cáo — dự kiến MM/YYYY, hiện đã có thể tiêm". Hồ sơ đang mang thai: xem F05.7 |
| Không còn trong độ tuổi tiêm — hỏi bác sĩ | Quá tuổi tối đa bắt đầu, hoặc phác đồ dang dở đã quá tuổi tối đa hoàn thành, **hoặc mũi kế tiếp không còn tiêm kịp trước tuổi tối đa** (max(hôm nay, ngày sớm nhất được phép) sau hạn chót, F05.4b) (ví dụ Rota ở bé 7 tháng; Hib sau 5 tuổi) — chỉ khi **chắc chắn** quá tuổi, tức là ở đầu trẻ của khoảng ngày sinh và tính từ ngày sớm nhất có thể của các mũi đã tiêm (P1, F05.4b). Khi không có bản ghi mũi tiêm nào ngoài những mũi được tách ra vì chắc chắn là mũi bổ sung (SAD §5.3 bước 2), khối này có nghĩa là không phác đồ nào của bệnh, kể cả phác đồ của sản phẩm đã ngừng, còn phủ độ tuổi đó, hoặc các phác đồ phủ độ tuổi này đã quá tuổi bắt đầu và không nhóm tuổi bắt đầu nào phía trên của cùng nhóm sản phẩm còn nhận được mũi 1. |
| Chỉ lưu trữ — không nhắc lịch | Mọi bệnh chỉ thông tin / không tính lịch (ví dụ dại), có hay chưa có mũi đã ghi, để mỗi bệnh đều hiện đúng một lần |
| Đã ghi nhận | Các mục có khai báo ghi nhận đang hiệu lực (F04.6). Xem bên dưới mục như vậy nói gì |
| Hoãn trong thai kỳ / Trong thai kỳ | Xem F05.7 |

**Điều che mất việc gấp thì phải nói ra** trong khối "Đã ghi nhận", còn khối vẫn thu gọn: chỉ ghi chú vaccine sống mới mở khối. Với "Hoãn đến một ngày" hoặc "Tôi chọn không tiêm lúc này", mục nói rằng có thể đã quá tuổi khi `OUT_OF_AGE` nằm trong các lý do. Nếu không thì nói rằng bệnh có giới hạn tuổi khi có phác đồ nào của bệnh trong bộ quy tắc có `maxAgeStart`, `maxAgeComplete` hoặc `startAge` có `max`: đó là một sự kiện của bộ quy tắc, không chép lại quy tắc nào của bộ máy. `startAge` có `max` không tính khi cùng sản phẩm có một phác đồ đang hiệu lực hôm nay không có giới hạn trên đó: bắt đầu muộn hơn chỉ là theo số mũi khác. Có `COMPLETE` thì không có câu này, vì không còn mũi nào để trễ. Mục có `PRE_PREGNANCY` còn nói cần tiêm xong trước khi mang thai bao lâu, vì ngày hoãn có thể vượt quá thời gian đó. Với bất kỳ khai báo nào trong bốn khai báo ghi nhận, mục có `IN_PREGNANCY` còn hiện câu về thai kỳ, để một ghi nhận làm từ nhiều năm trước không che mất. Câu chữ ở F05.13.

Các trạng thái "Không còn trong độ tuổi tiêm" **dựa trên tuổi** — quá tuổi tối đa bắt đầu hoặc hoàn thành — được ánh xạ sang ô **"Không khuyến cáo"** trong bảng theo độ tuổi (F06) để bảng và gợi ý không lệch nhau. Trạng thái còn phụ thuộc vào ngày tiêm của chính hồ sơ (mũi kế tiếp không còn kịp trước tuổi tối đa) không có ô tương ứng trong bảng, vì bảng không biết lịch sử tiêm.

**Phác đồ thay thế** (các phương án thay thế trong một phác đồ, ví dụ 2-3-4 hay 2-4-6 tháng; mọi phương án có cùng số mũi, F05.2): mỗi phương án được tính riêng. Ngày đến hạn — và ngày sớm nhất được phép lấy từ cùng phương án đó — theo phương án cho **ngày đến hạn sớm nhất**; ngày quá hạn theo phương án **muộn nhất**. Gộp giữa các phác đồ ứng viên và giới hạn tuổi tối đa: thứ tự gộp ở F05.3. Thẻ ghi "Có nhiều lịch tiêm cho mũi này — hỏi bác sĩ" và không nêu số tháng: lý do chỉ cho biết phác đồ, và không được nêu một phương án mà tuổi tối đa đã loại (P1). Không tự suy phương án từ khoảng cách đã tiêm. Mũi đã ghi là hợp lệ nếu thoả quy tắc mũi của ít nhất một phương án (F05.10).

Mỗi gợi ý hiển thị:
- Nhãn **TCMR (miễn phí tại trạm y tế)** hoặc **Dịch vụ (có phí)** theo **từng sản phẩm** liệt kê (xem F07). Với vaccine TCMR đang triển khai dần (Rota, phế cầu, HPV): ghi *"TCMR — có thể chưa triển khai tại địa phương, hỏi trạm y tế"*. Không hỏi tỉnh / thành của user.
- Nguồn trích dẫn + ngày cập nhật bộ quy tắc.
- Dòng miễn trừ chuẩn (F10.1 tầng 2).
- Nhãn "⚠️ dựa trên thông tin ước lượng" khi áp dụng.
- Dòng hạn chót "Hạn chót DD/MM/YYYY", có năm vì ngày đó có thể rơi sang năm sau, khi ngày đến hạn bị giới hạn (F05.4b).

Khi bộ quy tắc chưa có nguồn, ngày cập nhật và nhãn TCMR trong hợp đồng dữ liệu, như hiện nay, trang gợi ý không hiện mục nào trong ba mục đó và không tự đặt ra. Dòng miễn trừ chuẩn khi đó ghi "Tham khảo · Hỏi bác sĩ trước khi tiêm" và có trên mọi mục, ở mọi nhóm. Không phát hành bộ quy tắc thật trước khi nguồn, ngày cập nhật và nhãn TCMR của nó có trong hợp đồng dữ liệu và trên trang (P2, F10.1). Bộ quy tắc duy nhất đang được phục vụ hiện nay là dữ liệu minh hoạ, dùng khi phát triển, và trang nói rõ điều đó (F05.14).

**F05.4b Giới hạn tuổi tối đa (hạn chót)**

Với phác đồ có tuổi tối đa hoàn thành, bộ máy tính một **hạn chót** cho từng mũi kế tiếp, để, mỗi khi ngày sớm nhất được phép cho phép, ngày đến hạn không bao giờ rơi vào sau ngày cuối cùng mũi đó còn tiêm được mà vẫn kịp hoàn thành phác đồ:
- **L** = tuổi tối đa hoàn thành − 1 ngày, tính ở **đầu già** của toàn bộ khoảng ngày sinh (P1), cho mọi ngày mà bộ máy xét; việc một kết luận có chắc chắn hay không dùng giới hạn riêng của từng ngày đó. Tuổi tối đa là giới hạn loại trừ: ngày cuối cùng được phép là ngày sinh + tuổi tối đa − 1 ngày. Với mũi 1, L trong bảng dưới đây là ngày sớm hơn giữa L và ngày trước tuổi tối đa bắt đầu hoặc trước cận trên của nhóm tuổi bắt đầu cuối cùng (tính ở đầu già của khoảng con theo nhóm tuổi bắt đầu): quá ngày đó thì mũi 1 không còn tiêm được. Với mũi 1, L cũng nằm trong tuổi tối đa bắt đầu và tuổi tối đa hoàn thành của các nhóm tuổi bắt đầu phía trên nhóm đã chọn, trong các phác đồ của cùng sản phẩm, mỗi nhóm tính từ tuổi mà nhóm đó bắt đầu, vì mũi 1 tiêm ở những tuổi đó được xét theo nhóm đó (F05.5); nhóm mà độ tuổi kết thúc, với mọi ngày sinh có thể, vào hoặc trước ngày đầu tiên mũi 1 có thể tiêm (F) thì được bỏ qua, và nhóm phía trên không có tuổi tối đa riêng thì không thêm giới hạn.
- **L_k** (hạn chót của mũi k) = ngày muộn nhất cho mũi k mà từ đó các mũi còn lại, mỗi mũi tiêm vào ngày sớm nhất được phép theo phương án ít ràng buộc nhất của nó (tính cả khoảng cách tối thiểu từ mũi đầu, tuổi tối thiểu của các mũi sau và quy tắc cuối tháng), vẫn xong trước tuổi tối đa hoàn thành — ngày cuối cùng có thể tiêm mũi k mà vẫn còn đủ thời gian hoàn thành phác đồ. Khi chưa tiêm mũi nào, lấy thêm min với (tuổi tối đa bắt đầu − 1 ngày); cận trên của nhóm tuổi bắt đầu cuối cùng trong các phác đồ của sản phẩm cũng giới hạn mũi 1, tính ở đầu già của khoảng con theo nhóm tuổi bắt đầu (F05.5). Với mũi 1, L_k cũng nằm trong các nhóm phía trên như với L, mỗi nhóm tính theo tuổi tối đa bắt đầu của nó và ngày cuối cùng cho mũi 1 mà vẫn còn đủ thời gian hoàn thành phác đồ của chính nhóm đó.
- Khi có nhiều phác đồ ứng viên (không rõ sản phẩm, nhiều loại sản phẩm, sản phẩm ngoài danh mục), dùng **L nhỏ nhất** trong các ứng viên còn cần mũi k; khi chưa tiêm mũi nào, chỉ trong các ứng viên có sản phẩm còn được liệt kê hoặc không gắn sản phẩm, để sản phẩm được liệt kê không bao giờ bị giới hạn bởi phác đồ của sản phẩm mà mục không còn đề xuất (kể cả qua phiên bản quy tắc sau, F05.1). Giới hạn được áp dụng **sau** bước gộp ở F05.3. Mỗi ứng viên quá tuổi hay không theo giới hạn riêng của nó; phương án có F vượt giới hạn riêng của nó bị loại trước khi chọn phương án, và ứng viên chỉ quá tuổi khi mọi phương án đều bị loại. Mục chỉ quá tuổi khi mọi ứng viên còn cần mũi đều chắc chắn quá tuổi và không ứng viên nào đã đủ phác đồ.

Sau đó, với mũi kế tiếp k, đặt **F** = max(hôm nay, ngày sớm nhất được phép) (ngày đầu tiên kể từ hôm nay có thể tiêm mũi này):
| Trường hợp | Kết quả |
|---|---|
| F ≤ L_k | Ngày đến hạn và ngày quá hạn = min(giá trị hiện tại, L_k), bất kể khoảng đệm lấy từ nguồn nào. Nếu việc này làm sớm một trong hai ngày, mũi **bị giới hạn**: lý do `DUE_CAPPED_BY_MAX_AGE`, **không bao giờ 🔴**, hiện 🟠 tới L_k kèm "Hạn chót DD/MM/YYYY"; các email nhắc trước ngày đến hạn (7 ngày, 1 ngày) dùng ngày đến hạn đã giới hạn (F08). Nếu không, các ngày giữ nguyên và nhóm theo F05.4 |
| L_k < F ≤ L | Ngày đến hạn và ngày quá hạn bị giới hạn tại L, ngày cuối cùng mũi đó còn tiêm được, và mũi **không bao giờ 🔴**: 🟠 tới L, kèm "Có thể không kịp đủ phác đồ — hỏi bác sĩ sớm. Mũi này chỉ còn tiêm được đến hết ngày DD/MM/YYYY", không gọi là "Hạn chót" vì đó là ngày cuối còn đủ thời gian hoàn thành phác đồ (lý do `SERIES_MAY_NOT_COMPLETE` kèm ngày cuối cùng đó; chỉ mang tính thông tin: các mũi vẫn được tiêm tới tuổi tối đa). App có thể hiển thị chuỗi các mũi còn lại tính từ F, ở đầu trẻ của khoảng ngày sinh; bộ máy không tính chuỗi này |
| F > L | Khối "Không còn trong độ tuổi tiêm" khi điều này chắc chắn ở đầu trẻ của khoảng ngày sinh. Với mũi 1, để kết luận chắc chắn, không nhóm tuổi bắt đầu nào phía trên của cùng nhóm sản phẩm còn nhận được mũi này. Ngược lại, hiện ⚪ kèm "Nhập ngày sinh đầy đủ" (lý do `BIRTH_DATE_IMPRECISE`), kể cả khi ngày sinh đã đầy đủ nếu một nhóm phía trên còn nhận được mũi 1. Chắc chắn còn đòi hỏi tính từ ngày sớm nhất có thể của các mũi đã tiêm (đầu khoảng của ngày không đầy đủ; không dùng ngày thay thế cho mũi 1 không có ngày hoặc ngầm định): khi F > L chỉ đúng tính từ các ngày tiêm muộn hơn có thể → ⚪ "Có thể đã quá tuổi tiêm mũi tiếp theo — nhập ngày tiêm chính xác của mũi N để biết" (lý do `OUT_OF_AGE_UNCERTAIN`), và không suy ra mũi kế tiếp từ các ngày sớm nhất (P1) |

**F05.5 Ngày sinh không đầy đủ**
- **Tháng/năm hoặc chỉ năm** → tuổi là một *khoảng*; bộ máy xét cả hai đầu (đầu muộn hơn không vượt quá hôm nay). Quy tắc cho cùng kết quả ở hai đầu khoảng → gợi ý bình thường. Hai đầu chỉ khác nhau khi khác nhóm hoặc khối, số thứ tự mũi kế tiếp, lý do chặn (lý do làm kết quả thành ⚪), giới hạn tuổi tối đa (một kết quả bị giới hạn và một không, hoặc hai giới hạn có hạn chót khác nhau), hoặc, khi chưa tiêm mũi nào, có ngày hiển thị sau hạn chót của một vaccine hiển thị tại một ngày sinh sớm hơn trong khoảng theo phiên bản quy tắc có hiệu lực vào ngày hiển thị đó (F05.1), hoặc có vaccine hiển thị mà ở một ngày sinh sớm hơn trong khoảng không nhóm tuổi bắt đầu nào của sản phẩm đó nhận mũi 1, hoặc, khi đang mang thai, việc có là mục vaccine sống hay không (F05.7; hai kết quả không phải ⚪), không bao giờ chỉ vì các ngày; hai kết quả ⚪ giống nhau ở các điểm này là cùng một kết quả, bất kể các ngày của chúng được đối chiếu với những phiên bản quy tắc sau nào.
  - Khác biệt chỉ làm đổi **khoảng cách còn bao xa** tới một mốc — giữa khối "Chưa tới lịch tiêm", 🟡 và ✅ "Đang theo phác đồ" — **không** được coi là kết quả khác nhau: hiển thị kết quả của đầu muộn hơn kèm nhãn ước lượng.
  - Mọi khác biệt liên quan tới 🟠, 🔴, quá tuổi, giới hạn tuổi tối đa hoặc tính hợp lệ của mũi → ⚪ Chưa rõ, kèm "Nhập tháng sinh để gợi ý chính xác hơn".
  - Các ngày do tuổi tối thiểu hoặc khoảng cách quyết định lấy từ đầu **muộn hơn** (không bao giờ nhắc trước tuổi tối thiểu); các ngày bị giới hạn bởi tuổi tối đa lấy từ đầu **già** (F05.4b).
- **Tuổi tối đa**: nếu ở đầu già của khoảng tuổi đã có thể quá tuổi nhưng đầu trẻ chưa chắc chắn quá tuổi → ⚪ kèm "Nhập ngày sinh đầy đủ". Gợi ý này thay cho "Nhập tháng sinh để gợi ý chính xác hơn" mỗi khi một ngày sinh của khoảng đã quá tuổi còn ngày khác thì không, hoặc một kết quả được so sánh có lý do về giới hạn tuổi (tuổi tối đa, hạn chót, tiêm bù hoặc thay đổi quy tắc sắp tới), hoặc, khi đang mang thai, hai kết quả được so sánh không phải ⚪ khác nhau ở việc có là mục vaccine sống hay không, bất kể độ chính xác của ngày sinh.
- **Câu chữ khi chỉ một số ngày sinh cho lý do đó** (F05.13). Khi đi cùng `DUE_CAPPED_BY_MAX_AGE`, `SERIES_MAY_NOT_COMPLETE` hoặc `OUT_OF_AGE`, cả hai gợi ý được nối thêm " — bệnh này có giới hạn tuổi tiêm, có thể sắp hết hoặc đã quá", và vẫn không có ngày. Khi có `BIRTH_DATE_IMPRECISE`, `DOSE_AFTER_MAX_AGE`, `CATCH_UP_ASK_DOCTOR` và `RULE_CHANGE_PENDING` nói "có thể", vì lý do đó có thể chỉ đúng với một số ngày sinh.
- **Nhóm tuổi bắt đầu khi chưa tiêm mũi nào**: mỗi đầu khoảng ngày sinh dùng nhóm tuổi bắt đầu (phác đồ) có hiệu lực tại đầu đó, và hai kết quả được so sánh như trên. Khoảng ngày sinh được chia tại nơi lựa chọn nhóm tuổi thay đổi, và các đầu của mọi khoảng con đều được so sánh; khi tất cả thống nhất, kết quả lấy phác đồ và sản phẩm của đầu muộn hơn. Vì vậy năm sinh 2011, chưa tiêm HPV, hôm nay 2026-11-10 là ⚪ "Nhập tháng sinh để gợi ý chính xác hơn", vì người sinh ngày 2011-11-10 là 🟠. Tuổi rơi vào khoảng trống giữa hai nhóm tuổi dùng nhóm phía trên. Các ngày sinh mà các ngày của chúng được đối chiếu với những phiên bản quy tắc sau khác nhau (F05.1) là các kết quả khác nhau (⚪ kèm gợi ý thông thường).
- **Tuổi lúc tiêm** khi cả ngày sinh và ngày tiêm là khoảng: nếu hai đầu khoảng cho phác đồ khác nhau (ví dụ Gardasil 9: 14 vs 15 tuổi) → dùng phác đồ **nhiều mũi hơn** và gắn nhãn ước lượng. Quy tắc này chỉ áp dụng khi đã có mũi tiêm (nó nói về tuổi lúc tiêm một mũi đã ghi). Khi hoà, giữ mọi phác đồ hoà nhau, gộp thành phác đồ an toàn nhất (F05.3). Mũi 1 dùng để khớp ở đây là mũi được tính là mũi 1 theo chính phác đồ của nhóm đó ở một trong hai đầu khoảng ngày sinh, và cả một mũi mức 4 không có số thứ tự có thể là mũi 1; khi không có mũi nào như vậy, là mũi ở vị trí 1 hoặc mũi có ngày sớm nhất. Khi đã có mũi tiêm, một nhóm cũng khớp với tuổi lúc tiêm mũi 1 có thể rơi vào khoảng trống ngay dưới nó; khi không có ngày sinh, mọi nhóm đều có thể khớp.
- **Không có ngày sinh** → không tính gợi ý theo tuổi cho phác đồ chưa tiêm mũi nào. Với phác đồ đang dở, chỉ các mốc khuyến cáo tính từ ngày sinh mới được thay thế; các mốc tính từ mũi đầu hoặc mũi trước được tính bình thường, cũng như các mũi nhắc lại định kỳ. Hiển thị bảng theo độ tuổi để user tự đối chiếu. Khi chưa có F06, trang gợi ý không hiện bảng nào.
  - Mốc tính từ ngày sinh của mũi k: ngày đến hạn = max(ngày sớm nhất được phép, mũi trước + (mốc của mũi k − mốc của mũi k−1)), tức là giữ nguyên khoảng cách khuyến cáo giữa các mốc (ví dụ sởi mũi 2 = mũi 1 + 9 tháng, không phải + 1 tháng); gắn nhãn ước lượng.
  - Bỏ qua kiểm tra mũi theo tuổi (tuổi tối thiểu, tuổi tối đa bắt đầu, tuổi tối đa hoàn thành); vẫn giữ kiểm tra khoảng cách.
  - Mũi kế tiếp là ⚪ (lý do `NO_BIRTH_DATE`) nếu nó có tuổi tối thiểu không suy ra được từ tuổi tối thiểu của mũi 1 cộng các khoảng cách tối thiểu, hoặc nếu nó có tuổi tối đa hoàn thành. Tuổi tối đa bắt đầu chỉ áp dụng cho mũi 1.
  - Kiểm tra bộ quy tắc có thể xác nhận tuổi tối thiểu của một mũi ≤ tuổi tối thiểu của mũi 1 + tổng các khoảng cách tối thiểu ở giữa.

**F05.6 Giới tính để trống**
- Vẫn hiện gợi ý phụ thuộc giới tính, kèm ghi chú (ví dụ "áp dụng cho nữ"). Ghi chú này chờ đến khi bộ quy tắc cho biết bệnh nào phụ thuộc giới tính. Hiện bộ quy tắc chưa cho biết, nên không mục nào có ghi chú.
- **Ai thấy link mang thai.** Cờ đang mang thai và cờ dự định mang thai được đặt trên một trang riêng (F05.7), mở bằng link "Mang thai" trên trang "Sửa hồ sơ". Link nằm sau "Lưu" và "Huỷ", vì nó rời biểu mẫu mà không lưu nội dung đang gõ ở đó. Link **ẩn khi giới tính là Nam**, và với trẻ **chắc chắn dưới 10 tuổi**: tính đến hôm nay theo giờ Việt Nam vẫn chưa đủ 10 tuổi, kể cả khi tính từ ngày sinh sớm nhất mà ngày sinh đã lưu cho phép (ngày đầu của tháng hoặc của năm). Ngoài các trường hợp đó, với giới tính Nữ hoặc để trống, link hiện: từ sinh nhật 10 tuổi, khi năm sinh còn cho phép trẻ đã đủ 10 tuổi, và khi không có ngày sinh. Con số 10 là lựa chọn của sản phẩm, không phải quy tắc y khoa.
- **Khi đã có tình trạng được lưu thì link luôn hiện**, kể cả trên hồ sơ Nam hoặc hồ sơ trẻ em, để lúc nào cũng xem và xoá được tình trạng đó.
- **Ai thấy dòng về mang thai.** Khi chưa lưu tình trạng nào, trang gợi ý nói gợi ý được tính cho người không mang thai (F05.7) đúng ở những nơi link trên hiện: một quy tắc quyết định cả hai. Tình trạng đã lưu có dòng của nó trên mọi hồ sơ, bất kể giới tính hay tuổi.
- Việc ẩn link và ghi chú khi để trống giới tính là quy tắc của app: bộ máy gợi ý không đọc giới tính, và cờ mang thai đã lưu trên hồ sơ Nam vẫn được tôn trọng.

**F05.7 Cờ mang thai / dự định mang thai**
- **Trang.** Trang có tiêu đề "Mang thai", dưới tiêu đề là biệt danh của hồ sơ. Trang có ba lựa chọn: "Không, hoặc không muốn ghi", "Đang mang thai" và "Dự định mang thai". Lựa chọn đang lưu được chọn sẵn; chưa lưu gì thì chọn sẵn lựa chọn đầu. Khi chọn "Đang mang thai", trang hỏi "Ngày dự sinh", gõ theo ngày, tháng và năm. Lưu lựa chọn đầu sẽ xoá tình trạng. Ngày dự sinh đang ẩn thì không được lưu và không bị kiểm tra.
- **Ngày dự sinh bị từ chối.** Khi không lưu được vì lỗi nhập, phần đã gõ vẫn còn, app đánh dấu chỗ sai và nói bằng chữ cần làm gì:
  - ngày để trống hoặc điền dở: "Hãy nhập đủ ngày, tháng, năm dự sinh."
  - ngày không có thật: "Ngày này không có thật. Hãy kiểm tra lại."
  - năm không gồm đúng 4 chữ số, hoặc trước 1900: "Năm cần đủ 4 chữ số, từ 1900 trở đi."
  - ngày nằm ngoài khoảng cho phép bên dưới: "Ngày dự sinh phải sau hôm nay và không quá 10 tháng nữa."
- **Lưu.** Sau "Lưu" hoặc "Huỷ", app tới trang gợi ý của hồ sơ (F05.14); khi miễn trừ đã được chấp nhận, dòng về mang thai ở đó cho thấy kết quả. Lưu xong app cũng báo "Đã lưu hồ sơ “Bé Na”." Hồ sơ đã bị xoá và lỗi lưu trữ được báo như trên biểu mẫu hồ sơ (F01.2, F01.4), và hồ sơ đã xoá không sống lại. Lưu tình trạng vẫn giữ các bản ghi mũi tiêm, còn lưu hồ sơ hoặc lưu một mũi tiêm vẫn giữ tình trạng, kể cả từ biểu mẫu đã mở trước đó ở một thẻ khác. Nhấn đúp vào link hoặc vào "Lưu" không thay đổi gì ngoài một lần lưu đó.
- **Trang gợi ý nói gì.** Phía trên các nhóm, trang cho biết gợi ý được tính cho ai, kèm link "Thông tin mang thai" tới trang trên. Trang không bắt buộc trả lời (P4). Bộ máy coi tình trạng chưa ghi là không mang thai, nên trang nói rõ điều đó (P1).

| Tình trạng đang lưu | Dòng |
|---|---|
| chưa lưu, trên các hồ sơ F05.6 nêu | "Gợi ý này tính cho người không mang thai. Nếu đang mang thai hoặc dự định mang thai, hãy ghi vào hồ sơ." |
| đang mang thai, đến hết ngày dự sinh | "Đã ghi: đang mang thai, ngày dự sinh 01/05/2027. Hỏi bác sĩ trước khi tiêm bất kỳ vaccine nào." |
| đang mang thai, sau ngày dự sinh | "Ngày dự sinh 01/11/2026 đã qua, nên gợi ý này tính cho người không còn mang thai. Nếu đang mang thai, hãy cập nhật ngày dự sinh." Dòng này bao cả trường hợp sinh muộn và lần mang thai mới |
| dự định mang thai | "Đã ghi: dự định mang thai. Gợi ý này tính cho người chưa mang thai; nếu đã mang thai, hãy sửa lại." |

- **Đang mang thai**. Khi lưu, ngày dự sinh phải sau hôm nay và muộn nhất là 10 tháng lịch kể từ hôm nay. Nếu tháng đích không có ngày tương ứng thì lấy ngày cuối tháng. Cờ bật đến hết ngày dự sinh và tự tắt vào ngày kế tiếp. Ngày bật cờ (`setAt`) là ngày theo giờ Việt Nam lúc lưu tình trạng: máy chủ ghi ngày này cho hồ sơ có tài khoản, thiết bị ghi cho khách, theo cùng quy tắc. Ngày mới được ghi khi chưa có tình trạng trước đó, tình trạng trước đó là dự định mang thai hoặc đã qua ngày dự sinh, hoặc khi đổi tình trạng. Sửa ngày dự sinh khi cờ đang bật vẫn giữ ngày bật cờ. Bộ máy chỉ dùng ngày bật cờ để tính khoảng nhìn lại của `LIVE_VACCINE_BEFORE_PREGNANCY` bên dưới.
- **Dự định mang thai**: nhắc user xác nhận lại sau 6 tháng — **chỉ qua trung tâm thông báo trong app**, không qua email; nếu user chưa xác nhận thì cờ giữ nguyên và lời nhắc vẫn hiện.
- Sản phẩm có thuộc tính **vaccine sống** (admin nhập kèm nguồn). Khi "Đang mang thai" bật:
  - Các sản phẩm vaccine sống bị loại khỏi danh sách sản phẩm của mục. Nếu không còn sản phẩm nào và mục đang ở 🔴/🟠/🟡, mục chuyển sang khối **"Hoãn trong thai kỳ — hỏi bác sĩ"** và **không gửi email nhắc** (F05.11 tầng 8). Nếu còn sản phẩm không phải vaccine sống, mục ở nguyên nhóm và chỉ liệt kê các sản phẩm đó. Khi đang mang thai, sản phẩm vaccine sống cũng không bao giờ là căn cứ cho các ngày của mục: các ngày của mũi kế tiếp, hạn chót và phác đồ được dùng chỉ tính từ các phác đồ không phải vaccine sống. Phác đồ ứng viên (F05.3) có sản phẩm là vaccine sống bị bỏ qua khi tính các yếu tố này, dù đã tiêm mũi của nó hay chưa, miễn là còn một phác đồ ứng viên không phải vaccine sống ở mũi kế tiếp vẫn cung cấp sản phẩm không phải vaccine sống (sản phẩm của nó chưa ngừng, hoặc, với phác đồ chung, nó liệt kê một sản phẩm không phải vaccine sống) và chưa quá tuổi. Nếu không (ví dụ mọi phác đồ ứng viên không phải vaccine sống đều quá tuổi hoặc có sản phẩm đã ngừng, hoặc các mũi đã tiêm ghi tên một sản phẩm vaccine sống nên chỉ các phác đồ của sản phẩm đó là ứng viên) thì mục giữ các ngày của phác đồ vaccine sống, và khi đó mục chuyển sang "Hoãn trong thai kỳ — hỏi bác sĩ" như trên. Vì vậy không bao giờ hiển thị một ngày mà quy tắc của sản phẩm không phải vaccine sống còn lại không chấp nhận. Một mục là mục vaccine sống khi mọi sản phẩm nó liệt kê đều là vaccine sống; mục không liệt kê sản phẩm nào (phác đồ chung không liệt kê sản phẩm nào, phác đồ của sản phẩm đã ngừng, hoặc mũi nhắc lại) không bao giờ bị hoãn hay gắn ghi chú. Không lời giải thích nào trên mục nhắc tới phác đồ của sản phẩm vaccine sống (các ghi chú phác đồ an toàn nhất, nhóm tuổi bắt đầu và phương án thay thế bỏ chúng ra).
  - Mục ở 🔴/🟠/🟡 không liệt kê sản phẩm nào ghi "Đang mang thai — hỏi bác sĩ vaccine này có dùng được không": bộ máy chỉ hoãn những gì nó biết là vaccine sống, và với phác đồ hay mũi nhắc lại không liệt kê sản phẩm thì nó không biết điều đó.
  - Mục vaccine sống trong khối "Chưa tới lịch tiêm" hoặc ở ✅ "Đang theo phác đồ" có tháng dự kiến trước hoặc đúng ngày dự sinh thì không hiện ngày nào, cả tháng lẫn hạn chót, vì hạn chót có thể rơi vào thai kỳ: ở ✅ ghi "Đang theo phác đồ — mũi tiếp: sau sinh, hỏi bác sĩ", ở "Chưa tới lịch tiêm" ghi "Sau sinh — hỏi bác sĩ". Khi đang mang thai, không mục nào ghi "có thể tiêm từ" hay "hiện đã có thể tiêm": ghi chú xét theo tháng của ngày đến hạn, không bao giờ theo ngày sớm nhất được phép, nên vaccine sống có ngày đến hạn muộn hơn không có ghi chú dù ngày sớm nhất của nó có thể đã qua. Khi ngày sinh của hồ sơ là một khoảng, việc so sánh chạy theo từng ngày sinh: ngày dự kiến sớm nhất trong các ngày sinh mà mọi sản phẩm đều là vaccine sống là ngày được so sánh. Lý do của ghi chú là `POSTPARTUM_ASK_DOCTOR`.
  - Nếu một mũi đã ghi nhận có thể là vaccine sống được tiêm trong 3 tháng trước thời điểm thai kỳ có thể đã bắt đầu, hoặc từ thời điểm đó tới hôm nay → hiện "Có thể đã tiêm vaccine sống gần hoặc trong thai kỳ — hỏi bác sĩ" trên bệnh đó, dù ở nhóm nào, và nhóm thu gọn chứa nó được mở sẵn (lý do `LIVE_VACCINE_BEFORE_PREGNANCY`). Khoảng xét là [mốc bắt đầu - 3 tháng, hôm nay], trong đó mốc bắt đầu là ngày sớm nhất trong ba ngày: ngày bật cờ, ngày dự sinh trừ 10 tháng lịch (nếu tháng đích không có ngày tương ứng thì lấy ngày cuối tháng) và hôm nay. Nhờ vậy, bật cờ muộn không bao giờ làm khoảng xét ngắn lại. Một mũi có thể là vaccine sống nếu sản phẩm trong danh mục là vaccine sống, dù sản phẩm đó liệt kê những bệnh nào, hoặc nếu chưa xác định được sản phẩm trong danh mục có liệt kê bệnh đó và danh mục có ít nhất một sản phẩm vaccine sống liệt kê bệnh đó. Sản phẩm đã ngừng vẫn được xét trong cả hai trường hợp. Với ghi chú này, sản phẩm được xem là chưa rõ khi không ghi sản phẩm, chỉ nhập tên, sản phẩm không liệt kê bệnh đó hoặc phiên bản danh mục đang dùng không có sản phẩm đó. Mũi có thể là vaccine sống được tính nếu khoảng ngày tiêm trùng ít nhất một ngày với khoảng xét hoặc nếu không nhớ ngày tiêm. Mũi ghi sản phẩm không có trong phiên bản danh mục đang dùng vẫn có thể được tính. Nhờ vậy, sản phẩm hay ngày không rõ không bao giờ kém thận trọng hơn khi đã biết. Bản ghi có lỗi về ngày tiêm thì không được tính.
  - Khi cờ tự tắt, các mục này quay lại nhóm thường, kèm các ngày và ghi chú "Sau sinh — hỏi bác sĩ". Ghi chú (lý do `POSTPARTUM_ASK_DOCTOR`) kéo dài **3 tháng sau ngày dự sinh**, hoặc tới khi bệnh đó có bản ghi mũi tiêm có ngày chắc chắn sau ngày dự sinh (bản ghi không có ngày, hoặc có ngày có thể trước ngày dự sinh, vẫn giữ ghi chú); 3 tháng là hằng số hiển thị (F05.2), không phải giá trị y khoa. Chủ động xoá cờ sẽ xoá tình trạng mang thai và các ghi chú suy ra từ cờ, kể cả "Sau sinh — hỏi bác sĩ".
- Vaccine thường được cân nhắc trong thai kỳ (uốn ván, ho gà, cúm, RSV) hiển thị trong khối riêng **"Trong thai kỳ — hỏi bác sĩ về thời điểm"**: không xếp vào 5 nhóm, không có ngày đến hạn, không gửi email; nhãn TCMR theo nhãn của sản phẩm (F05.11 tầng 4). Bệnh chỉ thông tin nằm trong danh sách này vẫn ở khối "Chỉ lưu trữ", kèm ghi chú "Trong thai kỳ — hỏi bác sĩ về thời điểm".
- Quy tắc "trước mang thai" (MMR, thuỷ đậu ≥ 3 tháng) áp dụng khi cờ "Dự định mang thai" bật. Quy tắc này chỉ thêm ghi chú "Nên tiêm xong ít nhất 3 tháng trước khi mang thai" vào đánh giá bình thường của bệnh khi đánh giá có mũi kế tiếp (không thêm vào ✅ đã hoàn thành hay ⚪), với số và đơn vị của khoảng thời gian lấy từ quy tắc; tự nó không bao giờ tạo ra 🔴. Email không bao giờ nhắc tới mang thai hay dự định mang thai (F08).
- **Không** đưa mốc tuần thai cụ thể cho đến khi có nguồn chính thức đã kiểm chứng.

**F05.8 Phạm vi bệnh được tính lịch**
- **TCMR** theo TT 10/2024/TT-BYT và TT 13/2026/TT-BYT: 11 bệnh của TT 10/2024 cộng **phế cầu** và **HPV**. Mục "bệnh khác do Bộ trưởng quy định" không tính lịch.
- Phế cầu, HPV, Rota được tính lịch với **cả sản phẩm TCMR lẫn dịch vụ**.
- Vaccine dịch vụ phổ biến: cúm, HPV, phế cầu, Rota, MMR, thuỷ đậu, viêm gan A, não mô cầu, sốt xuất huyết (Qdenga), zona (Shingrix).
- **RSV**: chỉ thông tin trong thai kỳ (F05.7), không tính lịch: ngoài thai kỳ nó nằm trong khối "Chỉ lưu trữ", còn khi đang mang thai nó nằm trong khối "Trong thai kỳ".
- Bệnh / vaccine khác vẫn có trong danh mục nhưng **không tính lịch** → "Tham khảo bác sĩ".

**F05.9 Tính lại**
- Gợi ý được tính lại khi: hồ sơ hoặc lịch sử thay đổi; một phiên bản bộ quy tắc mới được xuất bản hoặc rollback; theo thời gian (tuổi tăng, mốc đến hạn).
- Trang gợi ý (F05.14) tính gợi ý từ dữ liệu trên thiết bị, cho ngày hiện tại theo giờ Việt Nam. Khi trang được hiện lại, trang đọc lại thiết bị, nên tình trạng mang thai hoặc mũi tiêm lưu ở thẻ khác được tính, và hồ sơ đã xoá ở đó cho trang không tìm thấy. Khối đang mở vẫn mở và tiêu điểm (focus) không di chuyển.
- **Sang ngày mới.** Trang kiểm tra ngày theo giờ Việt Nam mỗi phút và mỗi khi được hiện lại. Sang ngày mới, trang tính ngay gợi ý cho ngày đó bằng bộ máy đang có, rồi tải lại bộ quy tắc và các tạm ngưng (F11.8). Cho đến khi tải được, trang ghi "Gợi ý này dùng bộ quy tắc tải ngày 24/12/2026, chưa cập nhật cho hôm nay.", và khi tải lỗi còn có "Thử lại". Vì vậy khi mất mạng gợi ý vẫn còn, cho đúng ngày. Rời trang trước nửa đêm rồi mở lại trong cùng thẻ đó cũng như vậy. Sau khi tải lại trang, hoặc trong thẻ mới, không có mạng thì không có gợi ý.
- Khi lần tải của ngày mới cho thấy trang cũ hơn máy chủ, hoặc kết thúc bằng lỗi của app, trang không hiện gợi ý nào, chỉ hiện lỗi (F05.14): có thể có quy tắc hoặc tạm ngưng mà trang không đọc được.
- Bộ quy tắc và các tạm ngưng được tải một lần mỗi ngày theo giờ Việt Nam, nên phiên bản hoặc tạm ngưng phát hành trong ngày đến với trang đang mở vào ngày hôm sau, hoặc sau khi tải lại trang.

**F05.10 Mũi không hợp lệ**
- **Quá sớm**: mũi **mức 1** vi phạm tuổi tối thiểu, khoảng cách tối thiểu từ mũi trước hoặc khoảng cách tối thiểu từ mũi đầu → **không** được tính là hoàn thành mũi đó; bệnh xếp ⚪ kèm "{mũi}: có thể sớm hơn khuyến cáo — hỏi bác sĩ có cần tiêm lại không".
- **Sau tuổi tối đa**: mũi 1 chắc chắn tiêm sau tuổi tối đa bắt đầu, hoặc bất kỳ mũi nào chắc chắn tiêm sau tuổi tối đa hoàn thành → ⚪ kèm "{mũi}: tiêm sau độ tuổi khuyến cáo — hỏi bác sĩ" (lý do `DOSE_AFTER_MAX_AGE`; khi ngày sinh không đầy đủ: "{mũi}: có thể đã tiêm sau độ tuổi khuyến cáo — hỏi bác sĩ"); mũi đó không được tính.
- Mũi **mức 2–3** được kiểm tra ở cả hai đầu khoảng ngày đã giới hạn tới hôm nay [đầu kỳ, min(cuối kỳ, hôm nay)] (F04.2); chỉ vi phạm ở một đầu → ⚪ "{mũi}: chưa chắc đúng độ tuổi hoặc khoảng cách khuyến cáo — kiểm tra ngày của các mũi và ngày sinh, hoặc hỏi bác sĩ" (lý do `DOSE_POSSIBLY_INVALID`), kể cả khi sự chồng lấn đã được giải quyết bằng số thứ tự mũi (khoảng cách tối thiểu dương giữa các khoảng chồng lấn luôn bị vi phạm ở một đầu).
- **Nhiều phác đồ ứng viên** (F05.3): việc kiểm tra chạy theo từng ứng viên. Chỉ ra `DOSE_AFTER_MAX_AGE` khi mọi ứng viên đều thống nhất; nếu không thì ⚪ `CHECK_PRODUCT_NAME` (có sản phẩm không rõ) hoặc `MIXED_PRODUCTS` (mọi sản phẩm đều có tên). Khi các ứng viên không thống nhất, bộ máy không bao giờ kết luận "chưa tiêm mũi nào" hay "quá tuổi" từ việc một mũi không được tính. Các ứng viên không thống nhất khi một ứng viên cho `DOSE_AFTER_MAX_AGE` còn ứng viên khác tính mũi đó (hoặc đã đủ phác đồ mà không cần xét nó); ứng viên cũng không tính mũi đó thì không gây bất đồng, và khả năng vi phạm ở bất kỳ ứng viên nào đều được giữ.
- **Mũi sau một mũi mức 4 hoặc mũi ngầm định**: không kiểm tra được khoảng cách tối thiểu tới mũi trước không có ngày, nên bỏ qua khoảng cách này — mũi được tin là hợp lệ (được tính), kết quả gắn nhãn ước lượng kèm "{mũi}: không kiểm tra được khoảng cách — đối chiếu sổ tiêm" (lý do `INTERVAL_UNVERIFIABLE`), và bệnh có thể đạt ✅. Chỉ bỏ qua đúng khoảng cách đó: tuổi tối thiểu, các tuổi tối đa và khoảng cách tối thiểu từ mũi đầu luôn được kiểm tra khi có đủ ngày cần thiết. Nếu không có cách đặt (các) mũi không có ngày nào thoả mọi ràng buộc (với các mũi có ngày kề bên và khoảng ngày sinh) → ⚪ (lý do `DOSE_INVALID`), và một mũi không được tính: bản ghi khép lại dãy mũi không có ngày (mũi có ngày ngay sau dãy, bản ghi mức 4 vượt quá phác đồ, hoặc mũi không có ngày cuối cùng khi dãy nằm ở cuối lịch sử), hoặc, với các mũi mức 4 không đánh số và không lấp khoảng trống, mũi cuối trong số đó theo mã bản ghi; mũi ngầm định vẫn được tính. Khi các mũi không đánh số đó chỉ khớp ở một đầu của các khoảng ngày và có một ngày trong các khoảng đó không còn cách đặt nào khớp, kết quả là ⚪ `DOSE_POSSIBLY_INVALID` trên mũi có ngày mà cách đặt dịch chuyển (SAD §5.3 bước 5). Các mũi không có ngày được kiểm tra tuổi tối đa tại các ngày sớm nhất mà các mũi kề bên cho phép. Khoảng cách tối thiểu của mũi j không bao giờ được kiểm tra so với mũi j−2.
- **Phương án thay thế**: mũi đã ghi là hợp lệ nếu thoả quy tắc mũi của ít nhất một phương án thay thế; không bao giờ suy ra phương án từ mũi đó.
- **Phiên bản quy tắc**: mũi đã ghi là hợp lệ nếu thoả quy tắc có hiệu lực tại ngày tiêm **hoặc** quy tắc có hiệu lực hôm nay; mũi kế tiếp dùng quy tắc có hiệu lực hôm nay (F05.1). Quy tắc có hiệu lực tại ngày tiêm là một phác đồ có hiệu lực vào ngày đó, của sản phẩm của mũi (với mũi không có sản phẩm hoặc có sản phẩm khác, là phác đồ đúng cho mọi sản phẩm trong danh mục của bệnh), có nhóm tuổi bắt đầu có thể chứa tuổi lúc tiêm mũi 1; một phiên bản chỉ chấp nhận mũi với một phần khoảng ngày sinh hoặc khoảng ngày tiêm là khớp có thể, nó biến một vi phạm chắc chắn thành ⚪ nhưng không bao giờ chấp nhận mũi một cách chắc chắn; một phác đồ được phát hành lại không đổi không phải là một phiên bản riêng. Chi tiết: SAD §5.3 bước 5.
- **Thứ tự ưu tiên**: nếu người được tiêm chắc chắn đã quá tuổi và phác đồ vẫn chưa đủ kể cả khi tính mọi mũi đang bị nghi vấn, khối "Không còn trong độ tuổi tiêm" thắng các kết quả ⚪ này; nếu tính mũi bị nghi vấn sẽ làm đủ phác đồ thì giữ ⚪ (P1) (F05.11 tầng 5).
- **Dung sai** (nếu có) là trường của quy tắc, admin nhập kèm nguồn, mặc định 0. Dung sai **chỉ dùng khi kiểm tra các mũi đã tiêm**, áp dụng cho tuổi tối thiểu, khoảng cách tối thiểu và khoảng cách tối thiểu từ mũi đầu, **không bao giờ** cho các tuổi tối đa, và không bao giờ được dùng để tính ngày sớm nhất được phép hay ngày đến hạn (P1). Dung sai được kiểm tra ở cả hai đầu khoảng ngày (đã giới hạn tới hôm nay). Dung sai chỉ tính bằng ngày hoặc tuần, và cũng áp dụng khi đặt các mũi không có ngày vào giữa các mũi có ngày (ở trên).

**F05.11 Thứ tự ưu tiên**

Khi nhiều trạng thái cùng áp dụng cho một mũi kế tiếp, tầng đầu tiên áp dụng (từ cao xuống thấp) quyết định nhóm hoặc khối. Lý do từ các tầng bị che vẫn được giữ kèm đánh giá.
1. Bệnh chỉ thông tin → khối "Chỉ lưu trữ".
2. Khai báo ghi nhận đang hiệu lực (F04.6: đã có miễn dịch, bác sĩ khuyên không tiêm, hoãn đến ngày, chọn không tiêm lúc này) → khối "Đã ghi nhận".
3. Tạm ngưng bệnh, phác đồ hoặc quy tắc (F11.8) → ⚪ "Tạm ngưng tính lịch — tham khảo bác sĩ". Mục chỉ hiện dòng này, và ghi chú vaccine sống khi có: bộ máy vẫn giữ các lý do bị che, nhưng chúng dựa trên phần đã tạm ngưng. Mục vẫn giữ link tới trang của một bệnh (F05.14).
4. Đang mang thai và bệnh nằm trong danh sách "được cân nhắc trong thai kỳ" → khối "Trong thai kỳ" (F05.7).
5. **Chắc chắn đã quá tuổi** (F05.4a, xét ở đầu trẻ của khoảng ngày sinh và tính từ ngày sớm nhất có thể của các mũi đã tiêm, F05.4b; với mũi trước ở mức 4: hôm nay ≥ tuổi tối đa hoàn thành, bất kể ngày của các mũi trước) → khối "Không còn trong độ tuổi tiêm". Tầng này thắng các mặc định theo tình trạng lịch sử (lựa chọn 1 kể cả nút nhanh cho người lớn, lựa chọn 2), thắng mũi trước ở mức 4, và thắng tính hợp lệ của mũi khi phác đồ vẫn chưa đủ kể cả khi tính mọi mũi đang bị nghi vấn (nếu tính mũi bị nghi vấn sẽ làm đủ phác đồ thì giữ ⚪ — P1). Lý do: F04.5 ưu tiên những việc làm được ngay, và hỏi người 45 tuổi về Rota hay Hib chỉ gây nhiễu (P5). Khối này không bao giờ tô đỏ, và thu gọn trừ khi ghi chú vaccine sống làm nó mở sẵn (F05.4a).
6. Mặc định theo tình trạng lịch sử: ⚪ "Chưa nhập" (F03.6 lựa chọn 1, kể cả nút nhanh cho người lớn "Bạn đã từng tiêm chưa?"), ⚪ "Nên hỏi bác sĩ hoặc xét nghiệm" (lựa chọn 2, F04.5).
7. ⚪ do dữ liệu: khai báo về lịch sử "chưa rõ" (mức 5), tính hợp lệ của mũi (F05.10), mũi trước ở mức 4 (F04.2), hai đầu của ngày sinh không đầy đủ cho kết quả khác nhau (F05.5), không chắc chắn về sản phẩm (F05.3), không có ngày sinh (F05.5), bản ghi có ngày tiêm hoặc sản phẩm không dùng được (F05.1), không có phác đồ có hiệu lực hoặc thay đổi quy tắc sắp tới (F05.1), tiêm bù (F05.2), mũi có thể là mũi bổ sung (F05.2), có thể đã quá tuổi (F05.4b).
8. Nhóm tính được (F05.4, F05.4b) hoặc khối "Chưa tới lịch tiêm". Sau đó, với hồ sơ đang mang thai, các mục vaccine sống ở 🔴/🟠/🟡 chuyển sang khối "Hoãn trong thai kỳ" (F05.7).

Ghi chú: việc đặt tầng 5 trên tầng 6 đảo ngược thứ tự trước đây, khi "Chưa nhập" đứng trước bước kiểm tra tuổi tối đa.

**F05.12 Nhắc lại định kỳ**
- Mũi nhắc lại định kỳ bắt đầu sau khi phác đồ cơ bản đã đủ; số thứ tự mũi tiếp nối số thứ tự của phác đồ, nhưng câu chữ không nêu số (F05.13). Mũi nhắc lại không liệt kê sản phẩm (quy tắc nhắc lại không gắn sản phẩm), và tuổi tiêm bù cùng các kết luận về tuổi tối đa của phác đồ không áp dụng cho nó. Mỗi bệnh có tối đa một quy tắc nhắc lại có hiệu lực vào bất kỳ ngày nào. Mũi nhắc lại dùng quy tắc nhắc lại có hiệu lực hôm nay; khi một phiên bản sau của quy tắc của bệnh bắt đầu sau hôm nay và vào hoặc trước ngày quá hạn của mũi nhắc lại, phiên bản đó phải cho một mũi nhắc lại có cùng số thứ tự mũi và cùng ngày sớm nhất được phép, ngày đến hạn và ngày quá hạn, nếu không → ⚪ "Khuyến cáo sắp thay đổi — hỏi bác sĩ" (lý do `RULE_CHANGE_PENDING`, F05.1) và không hiện ngày nào.
- Bệnh chỉ có nhắc lại định kỳ (ví dụ cúm ở người lớn) được mô hình hoá thành một phác đồ một mũi cộng một quy tắc nhắc lại.
- Nhắc lại **"mỗi N tháng"**: ngày sớm nhất được phép = mũi cuối + khoảng cách tối thiểu; ngày đến hạn = ngày muộn hơn giữa mũi cuối + N tháng và ngày sớm nhất được phép, để quy tắc có khoảng cách tối thiểu dài hơn N tháng không bao giờ hiện ngày đến hạn trước ngày sớm nhất được phép (P1); ngày quá hạn = ngày đến hạn + max(khoảng đệm, 7 ngày) (F05.4).
- Nhắc lại **"theo mùa"**: ngày sớm nhất được phép = mũi cuối + khoảng cách tối thiểu; ngày đến hạn = ngày muộn hơn giữa ngày sớm nhất được phép và ngày bắt đầu khung mục tiêu; ngày quá hạn = ngày kết thúc khung (không có 7 ngày ân hạn). Khung mục tiêu là khung đầu tiên bắt đầu sau mũi cuối và kết thúc sau ngày muộn hơn giữa hôm nay và ngày sớm nhất được phép, nên mũi đã tiêm trong một khung không bao giờ làm khung đó đến hạn lại. Nếu hết khung mùa mà chưa tiêm, mũi kế tiếp chuyển sang khung của mùa sau (🟡 / ✅ / khối); **không bao giờ 🔴**.
- **Mũi cuối không rõ** — mũi cuối ở mức 4, hoặc, với người từ 18 tuổi trở lên ở ngày sinh muộn nhất có thể, phác đồ cơ bản là ⚪ do lịch sử (lựa chọn 2, lựa chọn 1 "Chưa nhập", mức 5) mà không có bản ghi mũi nào có ngày: theo hành vi của quy tắc khi mũi cuối không rõ (F05.2). "Coi như đến hạn" → 🟠 kèm nhãn ước lượng, không bao giờ 🔴 và không có email "Bạn đã tiêm chưa?"; "hỏi bác sĩ" → ⚪. Không có nguồn thì mặc định ⚪. Khi phác đồ là ⚪ do lịch sử, trạng thái 🟠 còn cần mỗi phiên bản sau của quy tắc bắt đầu sau hôm nay và vào hoặc trước ngày quá hạn của nó có quy tắc nhắc lại "coi như đến hạn" với cùng số thứ tự mũi và cùng ngày quá hạn; nếu không, mục vẫn là ⚪ do lịch sử. Mũi nhắc lại dựa trên giả định đã tiêm đủ mũi cơ bản (`BOOSTER_DUE` mà không có `COMPLETE`) ghi "Chưa rõ lịch sử tiêm nên tạm tính như đã tiêm đủ các mũi cơ bản — kiểm tra sổ tiêm, hoặc hỏi bác sĩ có cần tiêm từ đầu không". Mũi nhắc lại đến hạn hôm nay chỉ vì không biết ngày nào thì không hiện ngày đến hạn (F05.13).
- "Đã có miễn dịch" không chọn được cho bệnh có quy tắc nhắc lại định kỳ, bất kể thời gian hiệu lực của quy tắc (F04.6); ghi nhận đã lưu trên bệnh về sau mới có quy tắc như vậy bị bỏ qua, để bộ máy vẫn gợi ý mũi nhắc lại (F11.5).

**F05.13 Câu chữ của một gợi ý**

Bộ máy trả về nhóm hoặc khối, các ngày, sản phẩm và mã lý do; app chuyển chúng thành các dòng tiếng Việt dưới đây. Email có câu chữ riêng (F08). Ngày, số và tên trong các ví dụ chỉ để minh hoạ.

- Mỗi bệnh của bộ quy tắc nằm trong đúng một nhóm, là nhóm của nhóm kết quả hoặc khối mà bộ máy trả về. Không bao giờ suy ra nhóm hay khối từ các ngày hoặc mã lý do. Bệnh không có đánh giá, hoặc đánh giá không có cả nhóm lẫn khối, là lỗi, không bao giờ là một dòng bị thiếu.
- Trong một nhóm, giữ thứ tự của bộ máy. Nhóm trống được bỏ.
- **Đang mang thai** ở đây nghĩa là tình trạng đang lưu là mang thai và hôm nay không sau ngày dự sinh.

**Các nhóm**, theo thứ tự này. Từ "Chưa tới lịch tiêm" trở xuống là các nhóm thu gọn, nhưng nhóm có ghi chú `LIVE_VACCINE_BEFORE_PREGNANCY` được đánh dấu và mở sẵn: đó là ghi chú duy nhất về một việc đã xảy ra.

| Từ bộ máy | Tiêu đề |
|---|---|
| `overdue` | 🔴 "Quá hạn / cần tiêm bù" |
| `due` | 🟠 "Đến hạn" |
| `upcoming` | 🟡 "Sắp tới" |
| `unknown` | ⚪ "Chưa rõ" |
| `unknown` có `FORGOT_CHILDHOOD` và không có `SUSPENDED` | một nhóm con trong ⚪: "Nên hỏi bác sĩ hoặc xét nghiệm" |
| `complete` | ✅ "Đã hoàn thành" |
| `notYetScheduled` | "Chưa tới lịch tiêm" |
| `outOfAge` | "Không còn trong độ tuổi tiêm — hỏi bác sĩ" |
| `infoOnly` | "Chỉ lưu trữ — không nhắc lịch" |
| `acknowledged` | "Đã ghi nhận" |
| `pregnancyDeferred` | "Hoãn trong thai kỳ — hỏi bác sĩ" |
| `inPregnancy` | "Trong thai kỳ — hỏi bác sĩ về thời điểm" |

**Ngày, sản phẩm và nhãn.** Mục ⚪ và mục của khối khác "Chưa tới lịch tiêm" không hiện ngày mũi kế tiếp hay hạn chót, kể cả ngày mà một lý do mang theo; các ngày user đã ghi, trong {mũi}, trong một lần hoãn và trong dòng về ghi nhận đã lưu, vẫn hiện. Tháng là tháng của ngày đến hạn của mũi kế tiếp.

| Khi nào | Câu chữ |
|---|---|
| 🔴 🟠 🟡 | "Mũi 2", hoặc khi có `BOOSTER_DUE` là "Mũi nhắc lại"; sau đó "Ngày đến hạn: 10/01/2027" |
| như trên, có `BOOSTER_DUE`, `estimated`, và ngày sớm nhất = ngày đến hạn = hôm nay | "Mũi nhắc lại", không có ngày đến hạn: bộ máy đặt là hôm nay vì không biết ngày nào, và ngày đó sẽ đổi mỗi ngày |
| ✅ không có mũi kế tiếp | không có dòng: tiêu đề đã nói |
| ✅ có mũi kế tiếp và `BOOSTER_DUE` | "Mũi nhắc lại dự kiến 09/2027" |
| ✅ có mũi kế tiếp khác | "Đang theo phác đồ — mũi tiếp dự kiến 05/2027" |
| như trên, đang mang thai, có `POSTPARTUM_ASK_DOCTOR` | "Đang theo phác đồ — mũi tiếp: sau sinh, hỏi bác sĩ", và không có ngày |
| "Chưa tới lịch tiêm", hôm nay trước ngày sớm nhất được phép | "Chưa tới tuổi tiêm — dự kiến 04/2035" |
| "Chưa tới lịch tiêm", trường hợp còn lại, không mang thai | "Theo lịch khuyến cáo — dự kiến 08/2027, hiện đã có thể tiêm". Ở đây ngày sớm nhất được phép không bao giờ ở tương lai, nên tháng của nó không nói thêm gì |
| như trên, đang mang thai | "Theo lịch khuyến cáo — dự kiến 08/2027" |
| "Chưa tới lịch tiêm", đang mang thai, có `POSTPARTUM_ASK_DOCTOR` | "Sau sinh — hỏi bác sĩ", và không có ngày |
| `products` | "Vaccine: A, B", đúng các sản phẩm bộ máy liệt kê |
| 🔴 🟠 🟡 không có `products`, đang mang thai | "Đang mang thai — hỏi bác sĩ vaccine này có dùng được không" |
| có mũi kế tiếp kèm `SAFEST_SERIES`, và bệnh có mũi ghi tên vaccine gõ tay | "Chưa đối chiếu được tên vaccine đã nhập với danh mục — hỏi bác sĩ có cần thêm mũi này không": tên gõ tay được tính như không rõ sản phẩm, nên phác đồ mà nó đã làm đủ vẫn có thể còn mũi tiếp |
| `estimated` (F04.2) | "⚠️ dựa trên thông tin ước lượng", trừ bệnh đang tạm ngưng |

**Mã lý do.**

- **Nơi hiện** của một lý do: "⚪" chỉ trên mục chưa rõ; "có ngày" là trên 🔴 🟠 🟡 ✅ và "Chưa tới lịch tiêm"; "cả hai" là trên mục ⚪ và mục có ngày.
- **{mũi}** là mũi đã lưu mà lý do nêu: "Mũi tiêm ngày 15/03/2020", "Mũi tiêm tháng 03/2020", "Mũi tiêm năm 2020" hoặc "Mũi tiêm không nhớ ngày". Khi hai mũi của bệnh có cùng ngày, tên vaccine trong danh mục (không kèm nhãn đã ngừng) hoặc tên đã gõ được ghi thêm trong ngoặc, nếu biết. Nếu bộ quy tắc không có mã sản phẩm đã lưu thì không thêm tên. Lý do về một mũi bắt đầu bằng mũi đó, vì "mũi này" không có nghĩa trên một mục nói về một bệnh.
- Mục ⚪ hiện mọi lý do mà bảng cho hiện trên nó, theo thứ tự của bộ máy, câu chữ giống nhau chỉ một lần: không quy tắc nào nói lý do nào là chính.
- Bệnh đang tạm ngưng chỉ hiện việc tạm ngưng, và `LIVE_VACCINE_BEFORE_PREGNANCY` khi có. Link tới trang của một bệnh vẫn còn (F05.14).

| Mã | Nơi hiện | Tham số dùng | Câu chữ |
|---|---|---|---|
| `BIRTH_DATE_IMPRECISE` | ⚪ | `hint` | `birthMonth`: "Nhập tháng sinh để gợi ý chính xác hơn"; `fullBirthDate`: "Nhập ngày sinh đầy đủ". Khi đi cùng `DUE_CAPPED_BY_MAX_AGE`, `SERIES_MAY_NOT_COMPLETE` hoặc `OUT_OF_AGE`, cả hai gợi ý được nối thêm " — bệnh này có giới hạn tuổi tiêm, có thể sắp hết hoặc đã quá", và vẫn không có ngày |
| `NO_BIRTH_DATE` | ⚪ | không | "Chưa có ngày sinh nên chưa tính được lịch — nhập ngày sinh trong hồ sơ" |
| `INVALID_DATE` | ⚪ | `dose` | "{mũi}: ngày tiêm không hợp lệ — sửa lại ngày tiêm" |
| `OUT_OF_RANGE` | ⚪ | `dose` | như trên |
| `UNEXPECTED_VALUE` | ⚪ | `dose` | như trên |
| `DATE_IN_FUTURE` | ⚪ | `dose` | "{mũi}: ngày tiêm sau hôm nay — kiểm tra lại ngày tiêm" |
| `DATE_BEFORE_BIRTH` | ⚪ | `dose` | "{mũi}: ngày tiêm sớm hơn ngày sinh — kiểm tra lại ngày tiêm hoặc ngày sinh" |
| `UNKNOWN_PRODUCT` | ⚪ | `dose` | "{mũi}: vaccine đã ghi không có trong danh mục hiện tại — nhập lại tên vaccine theo sổ tiêm". Bộ quy tắc này không có mã sản phẩm đã lưu (F11.3) |
| `OVERLAPPING_ESTIMATED_DATES` | ⚪ | không | "Không rõ mũi nào tiêm trước — nhập ngày chính xác hơn hoặc số thứ tự của các mũi" |
| `NUMBERING_CONFLICT` | ⚪ | không | "Số thứ tự mũi bị trùng hoặc không khớp với ngày tiêm — kiểm tra lại số thứ tự và ngày tiêm" |
| `DOSE_INVALID` | ⚪ | `dose` | "{mũi}: có thể sớm hơn khuyến cáo — hỏi bác sĩ có cần tiêm lại không" |
| `DOSE_AFTER_MAX_AGE` | ⚪ | `dose` | "{mũi}: tiêm sau độ tuổi khuyến cáo — hỏi bác sĩ". Khi có `BIRTH_DATE_IMPRECISE`: "{mũi}: có thể đã tiêm sau độ tuổi khuyến cáo — hỏi bác sĩ" |
| `DOSE_POSSIBLY_INVALID` | ⚪ | `dose` | "{mũi}: chưa chắc đúng độ tuổi hoặc khoảng cách khuyến cáo — kiểm tra ngày của các mũi và ngày sinh, hoặc hỏi bác sĩ" |
| `DOSE_POSSIBLY_EXTRA` | ⚪ | `dose` | "{mũi}: bổ sung ngày tiêm, tên vaccine của mũi này hoặc ngày sinh để tính lịch". Nếu biết vaccine và có trong danh sách chọn, hãy chọn trong biểu mẫu mũi tiêm. Tên gõ tay không giúp bộ máy xác định sản phẩm (F11.3) |
| `PREVIOUS_DOSE_DATE_UNKNOWN` | ⚪ | `dose` | "{mũi}: cần kiểm tra sổ tiêm / hỏi bác sĩ" |
| `CHECK_PRODUCT_NAME` | ⚪ | không | "Kiểm tra tên vaccine trong sổ tiêm". Nếu sổ tiêm ghi rõ một sản phẩm có trong danh sách chọn, hãy chọn sản phẩm đó |
| `MIXED_PRODUCTS` | ⚪ | không | "Chưa rõ áp dụng lịch của loại vaccine nào cho các mũi đã tiêm — hỏi bác sĩ". Mã này cũng có sau một mũi duy nhất có tên gõ tay, nên câu chữ không nói là đã dùng nhiều loại |
| `OUT_OF_AGE_UNCERTAIN` | ⚪ | `numbers` | "Có thể đã quá tuổi tiêm mũi tiếp theo — nhập ngày tiêm chính xác của mũi 1, 2 để biết" |
| `NO_SERIES_IN_EFFECT` | ⚪ | không | "VaxBook hiện không có lịch tiêm cho bệnh này" |
| `CATCH_UP_ASK_DOCTOR` | ⚪ | không | "Lịch tiêm bù — hỏi bác sĩ". Khi có `BIRTH_DATE_IMPRECISE`: "Có thể cần lịch tiêm bù — hỏi bác sĩ" |
| `RULE_CHANGE_PENDING` | ⚪ | không | "Khuyến cáo sắp thay đổi — hỏi bác sĩ". Khi có `BIRTH_DATE_IMPRECISE`: "Khuyến cáo có thể sắp thay đổi — hỏi bác sĩ" |
| `NOT_ENTERED` | ⚪ | không | "Chưa nhập — kiểm tra sổ tiêm", hoặc khi bệnh đã có mũi được ghi: "Chưa nhập mũi tiếp theo — kiểm tra sổ tiêm"; khi có `variant: everVaccinated` và không có `SUSPENDED`, câu hỏi của F03.6 cùng các nút nhanh thay cho dòng này |
| `FORGOT_CHILDHOOD` | ⚪ | không | không có dòng: tiêu đề nhóm của nó đã nói. Khi có `variant: everVaccinated` và không có `SUSPENDED`, câu hỏi của F03.6 cùng các nút nhanh đứng đầu mục |
| `DECLARED_UNKNOWN` | ⚪ | không | "Chưa rõ đã tiêm hay chưa — bác sĩ có thể chỉ định xét nghiệm kháng thể hoặc tiêm bù". Khi đang mang thai: "Chưa rõ đã tiêm hay chưa — đang mang thai, hãy hỏi bác sĩ trước khi tiêm": với vaccine sống, câu đầu sẽ nói "tiêm bù" với người đang mang thai |
| `SUSPENDED` | ⚪ | không | "Tạm ngưng tính lịch — tham khảo bác sĩ" |
| `DUE_CAPPED_BY_MAX_AGE` | cả hai | `lastDay` | "Hạn chót 23/07/2026". Trên mục ⚪ không có `BIRTH_DATE_IMPRECISE` thì không có ngày: "Bệnh này có giới hạn tuổi tiêm, có thể sắp hết — hỏi bác sĩ sớm" |
| `SERIES_MAY_NOT_COMPLETE` | cả hai | `lastDay` | Trên mục ⚪ như dòng trên. Còn lại: "Có thể không kịp đủ phác đồ — hỏi bác sĩ sớm. Mũi này chỉ còn tiêm được đến hết ngày 12/08/2026". Không gọi là "Hạn chót": đó là ngày cuối còn đủ thời gian hoàn thành phác đồ. Khi đang mang thai và có `POSTPARTUM_ASK_DOCTOR`, chỉ còn câu đầu, "Có thể không kịp đủ phác đồ — hỏi bác sĩ sớm.", vì câu sau mang một ngày |
| `BOOSTER_DUE` | có ngày | không | là một phần của dòng mũi tiêm ở trên. Khi không có `COMPLETE` còn thêm: "Chưa rõ lịch sử tiêm nên tạm tính như đã tiêm đủ các mũi cơ bản — kiểm tra sổ tiêm, hoặc hỏi bác sĩ có cần tiêm từ đầu không". Khi có `COMPLETE`, không hiện ngày đến hạn (ở trên) và có mũi không nhớ ngày: "Có mũi tiêm không nhớ ngày nên tạm tính như đã đến hạn — nhập ngày tiêm nếu biết, hoặc hỏi bác sĩ" |
| `ALTERNATIVE_PLANS` | có ngày | không | "Có nhiều lịch tiêm cho mũi này — hỏi bác sĩ" |
| `SAFEST_SERIES` | có ngày | `candidates` | "Mỗi loại vaccine có thể có lịch riêng. VaxBook tính theo hướng an toàn nhất: nhiều mũi nhất, khoảng cách dài nhất. Đã so các lịch: A, B, lịch chung". Phác đồ không gắn sản phẩm là "lịch chung". Khi có ít hơn hai tên khác nhau thì bỏ câu cuối (F05.3) |
| `AGE_AT_START_UNCERTAIN` | có ngày | không | "Chưa chắc phác đồ nào đúng với tuổi lúc tiêm mũi đầu — hỏi bác sĩ" |
| `INTERVAL_UNVERIFIABLE` | có ngày | `dose` | "{mũi}: không kiểm tra được khoảng cách — đối chiếu sổ tiêm" |
| `PRODUCT_NOT_IN_CATALOG` | có ngày | không | "Chưa đối chiếu được tên vaccine đã nhập với danh mục — hỏi bác sĩ đã đủ mũi chưa". Tên gõ tay không được đối chiếu với danh mục, kể cả khi trùng tên trong danh mục (F04.1) |
| `PRE_PREGNANCY` | có ngày; "Đã ghi nhận" với hoãn hoặc "Tôi chọn không tiêm lúc này" | không | "Nên tiêm xong ít nhất 3 tháng trước khi mang thai". Số và đơn vị ("ngày", "tuần", "tháng" hoặc "năm") là `leadTime` của quy tắc `prePregnancy` đang hiệu lực hôm nay của bệnh |
| `POSTPARTUM_ASK_DOCTOR` | có ngày | không | đang mang thai: thay cho mọi ngày, xem ở trên. Sau ngày dự sinh: "Sau sinh — hỏi bác sĩ", bên cạnh các ngày |
| `IMPLIED_EARLIER_DOSES` | cả hai | `numbers` | "Tính như đã tiêm mũi 1, 2 dù chưa có trong lịch sử — kiểm tra lại số thứ tự mũi" |
| `SWITCHED_PRODUCT` | cả hai | không | "Đổi loại vaccine giữa chừng — hỏi bác sĩ" |
| `LIVE_VACCINE_BEFORE_PREGNANCY` | mọi mục, ở mọi nhóm | không | "Có thể đã tiêm vaccine sống gần hoặc trong thai kỳ — hỏi bác sĩ". Nhóm của mục được đánh dấu để mở sẵn |
| `IN_PREGNANCY` | "Chỉ lưu trữ", "Đã ghi nhận" | không | "Trong thai kỳ — hỏi bác sĩ về thời điểm". Trong khối riêng của nó thì tiêu đề đã nói |
| `DECLARED_IMMUNE` | "Đã ghi nhận" | không | "Đã có miễn dịch (xét nghiệm / đã mắc)" |
| `DECLARED_DOCTOR_ADVISED_AGAINST` | "Đã ghi nhận" | không | "Bác sĩ khuyên không tiêm" |
| `DECLARED_POSTPONED_UNTIL` | "Đã ghi nhận" | không | "Hoãn đến 01/03/2027", với ngày của khai báo đã lưu |
| `DECLARED_DECLINED` | "Đã ghi nhận" | không | "Tôi chọn không tiêm lúc này" |
| `COMPLETE` | không bao giờ | không | tiêu đề đã nói |
| `ON_TRACK` | không bao giờ | không | dòng của mũi kế tiếp đã nói |
| `OUT_OF_AGE` | "Đã ghi nhận" | không | với ghi nhận hoãn hoặc "Tôi chọn không tiêm lúc này": "Có thể đã quá độ tuổi tiêm — hỏi bác sĩ". Nơi khác không có dòng: tiêu đề đã nói. Mục ⚪ có thể mang mã này chỉ với một số ngày sinh |
| `INFO_ONLY` | không bao giờ | không | tiêu đề đã nói |
| `PREGNANCY_DEFERRED` | không bao giờ | không | tiêu đề đã nói |
| `FIRST_DOSE_DATE_ASSUMED` | không bao giờ | không | nhãn ước lượng, luôn đi cùng mã này |

**Ghi nhận đã lưu.** Mục gợi ý nói gì về khai báo đã lưu của bệnh đó (F04.6). Dòng đầu tiên khớp được tính; dòng có "thêm" bổ sung câu của nó vào các dòng phía trên. Một khai báo ghi nhận có còn hiệu lực hay không luôn đọc từ khối mà bộ máy trả về, không bao giờ từ ngày.

| Đã lưu | Câu trên mục |
|---|---|
| một khai báo ghi nhận, mục ở "Đã ghi nhận" | dòng của mã `DECLARED_*` ở trên |
| ghi nhận hoãn hoặc "Tôi chọn không tiêm lúc này" ở đó, có `OUT_OF_AGE` | thêm "Có thể đã quá độ tuổi tiêm — hỏi bác sĩ" |
| như trên, không có `OUT_OF_AGE` lẫn `COMPLETE`, bệnh có giới hạn tuổi (F05.4a) | thêm "Bệnh này có giới hạn tuổi tiêm — hỏi bác sĩ sớm", không kèm ngày |
| hoãn hoặc "Tôi chọn không tiêm lúc này" ở đó, có `PRE_PREGNANCY` | thêm dòng của mã đó ở trên |
| một trong bốn khai báo ghi nhận ở đó, có `IN_PREGNANCY` | thêm "Trong thai kỳ — hỏi bác sĩ về thời điểm" |
| ghi nhận bất kỳ, trên mục đang hiện tạm ngưng | không thêm gì: mục chỉ hiện việc tạm ngưng (F05.11), và link. Khai báo ghi nhận thắng tạm ngưng nên thuộc các dòng trên |
| ghi nhận bất kỳ, trên mục của "Chỉ lưu trữ"; "Đã có miễn dịch" mà bộ máy bỏ qua | "Ghi nhận “Đã có miễn dịch (xét nghiệm / đã mắc)” không được dùng cho bệnh này." Tên trong ngoặc kép là tên của ghi nhận đã lưu |
| ghi nhận hoãn, từ ngày hoãn đến trở đi | "Ghi nhận “Hoãn đến 01/03/2027” đã hết hạn. Gợi ý cho bệnh này tính như khi chưa ghi nhận gì." |
| "Không nhớ", trên mục ⚪ có `DECLARED_UNKNOWN` | dòng của mã đó ở trên |
| "Không nhớ" ở trường hợp còn lại, hoặc "Chưa tiêm mũi nào", bệnh chưa có bản ghi mũi tiêm | "Đã ghi ngày 26/12/2026: không nhớ đã tiêm hay chưa." hoặc "Đã ghi ngày 26/12/2026: chưa tiêm mũi nào." |
| một trong hai loại đó, bệnh đã có bản ghi mũi tiêm | cùng dòng đó, rồi "Bệnh này đã có mũi tiêm, nên gợi ý tính theo các mũi đã nhập." Ở "Chưa nhập xong" thêm "Nếu còn mũi chưa nhập, hãy xoá ghi nhận này." |

**F05.14 Trang gợi ý**

Mỗi hồ sơ có một trang gợi ý ở `/ho-so/:id`, mở bằng link "Gợi ý tiêm" ở danh sách hồ sơ (F03.4) và ở trang lịch sử tiêm (F04.1). Cho đến khi miễn trừ được chấp nhận, trang hiện miễn trừ thay cho gợi ý (F02.2). Dữ liệu của chính trang hiện ngay, từ thiết bị. Bộ máy chỉ được tải sau khi đã tick. Biểu mẫu mũi tiêm (F04.1) và trang của một bệnh (F04.6) cũng khởi động bộ máy, khi miễn trừ đã được chấp nhận, không chờ nó và không báo gì khi lỗi, để lần lưu ở đó có thể cảnh báo (F04.4) và dẫn tới việc tự động thoát (F03.6), kể cả trong một thẻ mới. Lần đầu khoảng 1,1 MB, sau đó lấy từ bộ nhớ đệm của trình duyệt. Không trang nào khác khởi động bộ máy.

Từ trên xuống:
1. Tiêu đề "Gợi ý tiêm", bên dưới là biệt danh của hồ sơ, để không ai đọc nhầm gợi ý của trẻ khác.
2. Các link "Lịch sử tiêm", "Sửa hồ sơ" và "Về danh sách hồ sơ". Các link này cũng có khi đang hiện miễn trừ, khi đang tải và sau mọi lỗi.
3. Các dòng áp dụng: các dòng trong bảng dưới, dòng về mang thai (F05.7), dòng về "Chưa nhập xong" (F03.6) và các dòng về bệnh không còn trong danh mục (F04.1, và ghi nhận ở bên dưới). Sang ngày mới còn có dòng của F05.9. Khi có lỗi thì không có gợi ý nào để các dòng này nói tới, nên trang chỉ hiện lỗi.
4. Các nhóm của F05.13. Năm nhóm kết quả được mở, "Nên hỏi bác sĩ hoặc xét nghiệm" nằm trong ⚪. Các khối được thu gọn, mỗi khối mở bằng một nút cho biết nó có bao nhiêu bệnh, "Xem 5 bệnh", và tên tiếp cận (accessible name) của nút thêm tiêu đề khối, "Xem 5 bệnh, Chưa tới lịch tiêm"; khối có ghi chú vaccine sống được mở sẵn, và tự mở nếu ghi chú đó xuất hiện khi trang đang mở. Mục nào cũng có dòng miễn trừ chuẩn (F05.4a). Không câu nào nói rằng không có gì đến hạn.

| Khi nào | Câu |
|---|---|
| bộ quy tắc là dữ liệu minh hoạ | "Đây là dữ liệu minh hoạ, chưa được kiểm chứng. Không dùng để quyết định tiêm." |
| đang tải | "Đang tính gợi ý… Lần đầu có thể mất một lúc." |
| luôn có, cùng gợi ý | "Tính cho ngày 25/12/2026, theo bộ quy tắc illustrative-vn-s2." |

**Nút nhanh.** Mục có câu hỏi (F03.6) hiện câu hỏi cùng ba nút "Đã tiêm", "Chưa tiêm", "Không nhớ". Các dòng khác của mục, dòng miễn trừ chuẩn và link tới ghi nhận vẫn còn. Với công nghệ trợ giúp, câu hỏi là tên của nhóm nút.

- Sau khi trả lời, trang giữ nguyên chỗ, không nhảy lên đầu, và tính lại gợi ý. Focus chuyển tới tên bệnh vừa trả lời, ở vị trí mới; nếu vị trí đó là một khối đang thu gọn thì khối mở ra. Dòng trạng thái cho biết đã lưu gì, không nói gì về kết quả:

| Câu trả lời | Dòng trạng thái |
|---|---|
| "Đã tiêm" | "Đã lưu một mũi tiêm phòng Sởi, không nhớ ngày. Nếu biết ngày tiêm, hãy sửa trong “Lịch sử tiêm”." |
| "Chưa tiêm" | "Đã ghi về Sởi: chưa tiêm mũi nào." |
| "Không nhớ" | "Đã ghi về Sởi: không nhớ đã tiêm hay chưa." |

- Khi câu trả lời đưa hồ sơ ra khỏi "Chưa nhập xong", dòng trạng thái cũng nói điều đó, trên một dòng riêng (F03.6). Khi đó trang lên đầu, nơi thấy được dòng này, và focus chuyển tới tiêu đề trang, như sau mọi lần lưu khác: thông báo nói về cả hồ sơ.

- Khi câu hỏi không còn đứng (F03.6), câu báo hiện ở mục của bệnh đó tại vị trí mới, với khối của nó đã mở. Câu này được đọc lên, và focus chuyển tới tên bệnh, như sau một câu trả lời: nếu không, người dùng chỉ thấy câu hỏi biến mất.
- Khi đang lưu một câu trả lời, trang không nhận câu trả lời khác, kể cả từ bàn phím. Trong nửa giây sau khi các mục đã đổi chỗ, trang không nhận chạm, nên chạm đúp không trả lời nhầm mục vừa trôi tới dưới ngón tay.

**Link tới ghi nhận.** Mục của bệnh ghi nhận được hoặc đã có ghi nhận (F04.6), ở mọi nhóm, đều có link tới trang của bệnh đó: "Ghi nhận", hoặc "Sửa ghi nhận" khi đã có ghi nhận. Tên tiếp cận thêm tên bệnh, "Ghi nhận, Sởi", "Sửa ghi nhận, Sởi". Trong khối thu gọn, link hiện khi khối đã mở. Trang lịch sử tiêm không có link này.

**Ghi nhận của bệnh không còn trong danh mục** không sinh ra mục gợi ý. Bên cạnh dòng về mũi tiêm của bệnh như vậy (F04.1), trang ghi "Có ghi nhận cho bệnh không còn trong danh mục, nên không được dùng cho gợi ý nào." và liệt kê từng ghi nhận kèm link: "Xem ghi nhận “Bác sĩ khuyên không tiêm”, ghi ngày 26/12/2026". Hồ sơ không giữ tên của bệnh như vậy, nên khi có nhiều hơn một thì các link được đánh số: "Xem ghi nhận 1: “…”, ghi ngày …".

**Lỗi.** Khi có lỗi, không nhóm nào được hiện, kể cả nhóm cũ. Ngày mới mà tải lỗi thì không tính là lỗi (F05.9): gợi ý đó là cho hôm nay. App không bao giờ tự tải lại.

| Lỗi | Câu | Người dùng làm được gì |
|---|---|---|
| một thẻ chạy bản cũ chặn dữ liệu | câu ở F01.2, trên mọi trang đọc dữ liệu | "Thử lại" |
| không tải được bộ quy tắc hoặc bộ máy | "Không tải được phần tính gợi ý. Dữ liệu của bạn vẫn còn trên thiết bị này." | "Thử lại" |
| không nạp được mã của bộ máy | "Không tải được phần tính gợi ý. Hãy kiểm tra kết nối mạng rồi tải lại trang." | "Tải lại trang" |
| trang cũ hơn máy chủ | "VaxBook đã có bản mới. Hãy tải lại trang để tiếp tục." | "Tải lại trang" |
| bộ máy từ chối dữ liệu của hồ sơ | "Không tính được gợi ý từ dữ liệu của hồ sơ này. Hãy kiểm tra ngày sinh trong hồ sơ và ngày giờ trên thiết bị." | link "Sửa hồ sơ" |
| lỗi của app, hoặc lỗi bất kỳ khác, như trình duyệt không có WebAssembly | "VaxBook gặp lỗi nên không tính được gợi ý. Dữ liệu của bạn vẫn còn trên thiết bị này." | không làm gì được trên trang này |

### F06 — Bảng tiêm chủng theo độ tuổi

- **Bản công khai** (khách xem được, tốt cho SEO): hàng = bệnh (kèm hàng con theo dòng sản phẩm, ví dụ viêm não Nhật Bản 3 loại, HPV Gardasil / Gardasil 9, viêm gan A / A+B); cột = mốc tuổi (0–18 tháng theo tháng; 2–18 tuổi theo năm; nhóm 19–26, 27–45, 46–64, ≥ 65); ô có 3 trạng thái: **Lịch tiêm chuẩn / Lịch tiêm khuyến cáo (tiêm bù) / Không khuyến cáo**, kèm số mũi.
- **Bản cá nhân hoá**: tô cột tuổi hiện tại của hồ sơ và đánh dấu các mũi đã tiêm.
- **Mobile**: không hiển thị lưới; hiển thị danh sách theo nhóm tuổi, chạm để xem chi tiết. Lưới đầy đủ chỉ trên màn hình lớn.
- Bảng được sinh ra từ **cùng bộ quy tắc** mà bộ máy gợi ý dùng (một nguồn sự thật). Ô "Không khuyến cáo" của bảng chỉ khớp với khối "Không còn trong độ tuổi tiêm" đối với các trạng thái **dựa trên tuổi**; trạng thái phụ thuộc vào ngày tiêm của hồ sơ (mũi kế tiếp không còn kịp trước tuổi tối đa, F05.4b) không có ô tương ứng (F05.4a).
- Đầu bảng (cả bản công khai lẫn cá nhân hoá) có dòng miễn trừ chuẩn (F10.1 tầng 2). Bản công khai không cần tick miễn trừ (F02.2).

### F07 — Danh mục bệnh & vaccine

- **Bệnh**: tên, mô tả ngắn, các sản phẩm phòng bệnh, nguồn. Hiện "Có sản phẩm TCMR" nếu ít nhất một sản phẩm có nhãn TCMR còn hiệu lực.
- **Sản phẩm**: tên, nhà sản xuất, nước sản xuất, các bệnh phòng được (quan hệ nhiều-nhiều), phác đồ theo tuổi bắt đầu, thuộc tính vaccine sống, nguồn (tờ hướng dẫn sử dụng nếu có).
- **Nhãn TCMR** gắn theo **sản phẩm × nhóm đối tượng** (tuổi từ–đến, giới tính, năm sinh nếu có), có ngày hiệu lực từ–đến và ghi chú phạm vi — vì cùng một bệnh có thể có cả sản phẩm TCMR lẫn dịch vụ.
- Mỗi trang bệnh / sản phẩm có dòng miễn trừ chuẩn (F10.1 tầng 2).
- **Link "Xem tại VNVC / Long Châu"**: admin nhập tay URL trang sản phẩm. Không thu thập dữ liệu từ trang của họ.
- **Không có giá** trong MVP.

### F08 — Thông báo

- **Trung tâm thông báo trong app** (biểu tượng chuông) + **banner "sắp đến hạn"** trên trang gợi ý.
- **Email nhắc lịch**: gửi trước **7 ngày** và **1 ngày** so với ngày đến hạn (định nghĩa ở F05.4; với mũi bị giới hạn bởi tuổi tối đa là ngày đến hạn đã giới hạn, F05.4b). Thêm **một lần duy nhất** "Bạn đã tiêm chưa?" vào **ngày thứ 7 sau ngày đến hạn** nếu vẫn chưa có mũi; không lặp lại. Với khoảng đệm từ 7 ngày trở xuống, đây chính là ngày quá hạn (ngày đến hạn + max(khoảng đệm, 7 ngày), F05.4). Mục ở khối ngoài 5 nhóm (F05.4a, kể cả "Chưa tới lịch tiêm") và mục ⚪ không gửi email; mũi nhắc lại hiện 🟠 theo "coi như đến hạn" sau một mũi cuối không rõ không có email "Bạn đã tiêm chưa?" (F05.12).
  - **Gộp theo tài khoản**: mỗi ngày mỗi tài khoản nhận **tối đa một** email, gồm mọi mũi của mọi hồ sơ có ngày đến hạn đúng 7 ngày hoặc 1 ngày sau ngày gửi, hoặc **đã qua ngày đến hạn đúng 7 ngày** (ví dụ "Sắp đến hạn: Bé Na – Rota mũi 2; Mẹ – Cúm mùa"). Mỗi (mũi, ngày đến hạn, mốc) chỉ gửi một lần.
  - Nội dung được **tính lại lúc gửi** theo dữ liệu và phiên bản quy tắc hiện hành: mũi đã được ghi, hồ sơ đã xoá, hồ sơ đã tắt nhắc, hoặc hạn đã đổi thì không gửi theo hạn cũ.
  - Hạn dựa trên ngày ước lượng ghi kèm "(ước lượng)".
  - Chỉ gửi khi user đã đồng ý nhận email nhắc lịch (F02.3).
  - **Tiêu đề và dòng xem trước luôn trung tính** (ví dụ "VaxBook: bạn có lịch nhắc mới"): không có biệt danh, tên bệnh, tên vaccine.
  - Thân email không có ngày sinh, số lô, ghi chú, nơi tiêm; **không bao giờ** nhắc tới mang thai hay dự định mang thai; cuối email có dòng miễn trừ chuẩn.
  - Nội dung chỉ là nhắc lịch: **không** quảng cáo, không khuyến mãi.
- **Cài đặt thông báo**: bật / tắt email (chính là ghi hoặc rút đồng ý "Nhận email nhắc lịch"; bật lại phải tick đồng ý lại); bật / tắt nhắc lịch **cho từng hồ sơ**; mục "Thông báo đẩy" hiển thị nhãn **"Sắp có"**.
- Khách: chỉ có banner trong app, không email, không chuông.

**F08.1 Sự kiện thông báo**
| Sự kiện | Trong app | Email | Khách |
|---|---|---|---|
| Mũi đến hạn sau 7 ngày / 1 ngày | Có | Có (gộp) | Chỉ banner |
| Đã qua ngày đến hạn 7 ngày mà chưa ghi mũi ("Bạn đã tiêm chưa?", một lần) | Có | Có (gộp) | Chỉ banner |
| Xác nhận lại "Dự định mang thai" | Có | Không | Chỉ banner |
| Hỏi lại "Tôi chọn không tiêm lúc này" sau 12 tháng (F04.6) | Có | Không | Chỉ banner |
| "Hoãn đến [ngày]" đã tới ngày (F04.6) | Có | Không | Chỉ banner |
| Quy tắc / bệnh bị "Tạm ngưng tính lịch" (F11.8) có ảnh hưởng tới hồ sơ | Có (gộp với dòng dưới) | Không | Banner |
| Gợi ý của hồ sơ đổi nhóm hoặc đổi hạn do phiên bản quy tắc mới / rollback | Một thông báo gộp, kèm link ghi chú thay đổi (F10.2) | Không | Banner ở lần mở kế tiếp |

### F09 — Bản in lịch sử tiêm

- Trang in (in bằng trình duyệt / lưu PDF) toàn bộ lịch sử của **một hồ sơ**: bệnh, sản phẩm, ngày (kèm độ chính xác), số mũi, nơi tiêm, số lô.
- Chân trang: *"Do người dùng tự khai, không phải giấy xác nhận y tế"* + miễn trừ trách nhiệm.

### F10 — Minh bạch dữ liệu & miễn trừ trách nhiệm

**F10.1 Miễn trừ trách nhiệm 4 tầng**
1. Onboarding: tick bắt buộc, có phiên bản (F02.2).
2. **Dòng miễn trừ chuẩn** "Tham khảo · Nguồn: … · Hỏi bác sĩ trước khi tiêm" — một mẫu duy nhất, xuất hiện ở **mọi nơi hiển thị lịch hoặc gợi ý**: thẻ gợi ý, banner "sắp đến hạn", mục trong trung tâm thông báo, email nhắc lịch, đầu bảng theo độ tuổi (cả hai bản), trang bệnh / sản phẩm. Khi bộ quy tắc chưa có nguồn, dòng trên trang gợi ý ghi "Tham khảo · Hỏi bác sĩ trước khi tiêm", không có "Nguồn: …", và không hiện ngày cập nhật hay nhãn TCMR; không phát hành bộ quy tắc thật trước khi nó có đủ cả ba (F05.4a).
3. Chân trang bản in (F09).
4. Trang "Về dữ liệu" (F10.2).

**F10.2 Trang "Về dữ liệu"**
- Nguồn dữ liệu: Sổ tiêm chủng VNVC (bản in, năm phát hành chưa rõ); TT 10/2024/TT-BYT; TT 13/2026/TT-BYT; tờ hướng dẫn sử dụng sản phẩm.
- **Thứ tự ưu tiên nguồn**: văn bản Bộ Y tế > tờ hướng dẫn sử dụng > sổ / trang của chuỗi tiêm chủng. Khi có khác biệt, ghi chú rõ.
- Ngày cập nhật và số phiên bản bộ quy tắc hiện hành, kèm **ghi chú thay đổi** bằng ngôn ngữ thường của từng phiên bản (F11.5).
- Nói rõ: dữ liệu được rà soát bằng AI và người vận hành, **chưa được bác sĩ kiểm định** (cập nhật khi có).
- Giai đoạn beta: dữ liệu **không được sao lưu**, có thể mất khi máy chủ gặp sự cố; nên tải dữ liệu định kỳ. Khi có sao lưu: thời hạn dữ liệu đã xoá còn trong bản sao lưu (F01.4).
- Người vận hành **không khôi phục tài khoản thủ công** khi user mất quyền truy cập email (F01.6).
- Sản phẩm phi lợi nhuận, do cá nhân vận hành; cách liên hệ / báo lỗi.

**F10.3 "Báo sai dữ liệu"**
- Nút trên mỗi gợi ý, mỗi bệnh, mỗi sản phẩm, mỗi ô của bảng theo độ tuổi. Khách cũng gửi được.
- Báo cáo **chỉ lưu**: loại lỗi (sai liều / sai khoảng cách / sai tuổi / sai nhãn TCMR / sai nguồn / có thể gây hại / khác), mô tả, nguồn tham khảo (tuỳ chọn), mã đối tượng bị báo (quy tắc / bệnh / sản phẩm / ô bảng), số phiên bản bộ quy tắc lúc báo.
- **Không** lưu tài khoản, hồ sơ hay biệt danh. Ngay trên ô mô tả: "Vui lòng không ghi tên, ngày sinh hay thông tin sức khoẻ của người thật."
- Báo cáo vào hàng chờ của admin (F11.6); có thể chuyển thành changeset qua MCP (F12) sau khi được kiểm duyệt.

### F11 — Admin

- **F11.1** Chỉ admin (chủ dự án) truy cập. Trang admin chỉ quản lý danh mục, quy tắc và hàng chờ báo lỗi; **không có** màn hình xem, tìm hay sửa tài khoản, hồ sơ, lịch sử tiêm của user (chỉ có số đếm tổng hợp).
- **F11.2** Quản lý: bệnh, sản phẩm, quan hệ sản phẩm–bệnh, phác đồ, quy tắc (mọi loại ở F05.2), nhãn TCMR (theo sản phẩm × nhóm đối tượng, kèm ngày hiệu lực và ghi chú phạm vi), nguồn trích dẫn, link nơi cung cấp.
- **F11.3 Changeset**: mọi thay đổi dữ liệu y khoa / danh mục đi qua **changeset** (gói thêm / sửa / xoá). Xoá là **xoá mềm**.
  - Sản phẩm đã xoá mềm vẫn nằm trong danh mục cùng phác đồ của nó. Lịch sử tiêm hiện tên kèm "Không còn trong danh mục" trong ngoặc. Khi sửa chính mũi có sản phẩm đó, tên vẫn có trong danh sách chọn và nhãn nằm bên dưới danh sách. Với mũi khác của vaccine đó, người dùng gõ tên. Sản phẩm đã ngừng được tính như không rõ sản phẩm khi chọn phác đồ ứng viên (F05.3) và không được tính là sản phẩm ngoài danh mục. Nếu bộ quy tắc hiện hành không có mã đã lưu, chẳng hạn sau khi quay lại phiên bản cũ, lựa chọn trên biểu mẫu sửa ghi "Vaccine đã ghi". Dòng dưới danh sách chọn và dòng trong lịch sử đều ghi "Vaccine không còn trong danh mục". Mã được giữ cho đến khi người dùng chọn mục khác. Nếu tên gõ tay của vaccine đã ngừng vẫn khiến mũi đó chỉ có thể là mũi bổ sung và hai cách tính cho kết quả khác nhau, gợi ý vẫn là ⚪ `DOSE_POSSIBLY_EXTRA` (F05.2).
- **F11.3a Vòng đời changeset**: Nháp → Chờ duyệt → Đã duyệt → Đã xuất bản; cùng hai trạng thái Từ chối và Lỗi thời.
  - MCP chỉ sửa changeset ở trạng thái **Nháp**. Gửi duyệt thì khoá thành một **bản sửa có số hiệu**; mọi sửa đổi sau đó tạo bản sửa mới, đưa về Nháp và làm kết quả rà soát + kiểm thử cũ hết hiệu lực.
  - Admin duyệt đúng một số bản sửa.
  - Mỗi changeset ghi **phiên bản gốc**. Khi phiên bản hiện hành đã đổi → changeset chuyển **Lỗi thời**, phải cập nhật lên phiên bản mới (cảnh báo nếu cùng sửa một trường) và rà soát + kiểm thử lại.
- **F11.4 Duyệt**: xem diff so với phiên bản hiện hành, xem kết quả AI rà soát (F13) và kết quả chạy ca kiểm thử; duyệt hoặc từ chối. Trích dẫn tới nguồn "(CHƯA KIỂM CHỨNG)" hoặc đã bị thay thế được cảnh báo trên trang duyệt. Admin thấy các lỗi kiểm tra bộ quy tắc (F05.2) bằng tiếng Việt; thông điệp của các kiểm tra thêm ở v1.3 là: `AFTER_SERIES_NOT_IN_EFFECT` "Quy tắc nhắc lại có hiệu lực vào ngày phác đồ cơ bản của nó không có hiệu lực — giới hạn thời gian hiệu lực của quy tắc trong thời gian hiệu lực của phác đồ"; `RULE_VALIDITY_BOUNDED` "Quy tắc có ngày hết hiệu lực — kiểm tra quy tắc thay thế (nếu có) cho cùng các ngày"; `DUE_PAST_BRACKET_MAX` "Ngày đến hạn hoặc quá hạn của mũi 1 có thể rơi vào nhóm tuổi bắt đầu phía trên, vốn có tuổi tối đa riêng — kiểm tra các nhóm tuổi bắt đầu"; `PRE_PREGNANCY_NO_LIVE_PRODUCT` "Quy tắc trước mang thai cho bệnh không có vaccine sống trong danh mục — kiểm tra thuộc tính vaccine sống". Các thông điệp thêm ở v1.5 gồm `EXTRA_DOSE_PRODUCT_OFFERED_BEFORE_MAX_AGE` "Phác đồ có thể đề xuất vaccine này ở độ tuổi mà quy tắc mũi bổ sung được phép vẫn tách mũi tiêm ra làm mũi bổ sung — kiểm tra tuổi tối thiểu và khoảng cách tối thiểu của phác đồ"; `FIRST_DOSE_MIN_AGE_ABOVE_REACH` "Tuổi tối thiểu của mũi 1 có thể muộn hơn độ tuổi mà nhóm tuổi bắt đầu này nhận mũi 1 thay cho nhóm tuổi phía dưới, nên mũi 1 tiêm đúng ngày đã đề xuất có thể bị coi là không hợp lệ — kiểm tra tuổi tối thiểu của mũi 1 và các nhóm tuổi bắt đầu".
- **F11.5 Xuất bản & rollback**
  - Điều kiện xuất bản (đủ cả 4): (1) bản sửa cuối có kết quả rà soát từ **đủ 5 vai trò** (F13); (2) không còn phát hiện mức cao ở trạng thái Mở; (3) không còn ca kiểm thử thất bại; (4) mọi quy tắc tính lịch có ít nhất một trích dẫn ghi **vị trí cụ thể** (điều / khoản / trang).
  - Xuất bản tạo **phiên bản bộ quy tắc mới**, kèm **ghi chú thay đổi** bằng ngôn ngữ thường (hiện ở F10.2).
  - **Rollback** luôn tạo một phiên bản mới có nội dung bằng phiên bản đích, bắt buộc ghi lý do, không cần rà soát lại (phiên bản đích đã từng qua cổng); mọi changeset đang mở chuyển Lỗi thời. Rollback **giữ nguyên** mọi tạm ngưng tính lịch (F11.8) đang có hiệu lực, kể cả khi phiên bản đích tạo trước lần tạm ngưng; chỉ gỡ tạm ngưng qua changeset theo F11.8. Tạm ngưng nhắm tới thứ mà phiên bản hiện hành không có thì bị bỏ qua, khai báo theo bệnh của một bệnh mà phiên bản hiện hành không có cũng vậy; cả hai không bao giờ chặn gợi ý của hồ sơ. Ghi nhận "Đã có miễn dịch" đã lưu trên bệnh về sau mới có quy tắc nhắc lại định kỳ bị bỏ qua, để bộ máy gợi ý mũi nhắc lại (F04.6).
- **F11.6 Hàng chờ báo lỗi**: danh sách báo cáo từ F10.3; trạng thái Mới → **Đã kiểm duyệt** (admin đã đọc và che thông tin cá nhân nếu có) → Đang xử lý → Đã xử lý / Bỏ qua (bắt buộc lý do); liên kết tới changeset. Báo cáo loại "có thể gây hại" đứng đầu hàng chờ.
- **F11.7 Nhật ký** (chỉ ghi thêm, không sửa / xoá): mọi thay đổi kèm ai đề xuất (admin hay AI, vai trò nào), thời điểm, nguồn trích dẫn; duyệt / từ chối (kèm số bản sửa); xuất bản; rollback (kèm lý do); tạm ngưng / khôi phục tính lịch (kèm lý do); bác bỏ phát hiện (kèm lý do); mọi lệnh ghi của MCP.
- **F11.8 Tạm ngưng tính lịch (van an toàn khẩn cấp)**
  - Admin tạm ngưng tính lịch cho **một phác đồ (Series), một quy tắc đặc biệt (Rule) hoặc một bệnh** khi phát hiện lỗi nguy hiểm trong phiên bản đang xuất bản. Không tạm ngưng từng quy tắc mũi riêng lẻ (tránh phác đồ "đúng một nửa").
  - Tạm ngưng một phác đồ → chỉ các mục do phác đồ đó sinh ra, kể cả mục có các ngày hiển thị đã được đối chiếu với phác đồ đó như một phiên bản sau (F05.1) và, khi ngày sinh không đầy đủ, mục mà phác đồ đó sinh ra ở một số ngày sinh có thể. Điều này đã bao gồm phác đồ chỉ còn trong giới hạn tuổi ở một số ngày sinh có thể. Nếu kết quả giống nhau dù tính hay tách một mũi có thể là mũi bổ sung (F05.2), tạm ngưng cũng áp dụng khi phác đồ sinh ra mục đó theo cách tách mũi. Tạm ngưng cũng áp dụng khi ngày hiển thị chạm tới ngày một phác đồ được ban hành lại nguyên vẹn từ phác đồ đã sinh ra mục đó bắt đầu có hiệu lực. Phác đồ ban hành lại với quy tắc khác đã được xét như một phiên bản sau. Danh sách phác đồ của mục không đổi. Tạm ngưng một quy tắc → chỉ các mục do quy tắc đó sinh ra: mũi nhắc lại của quy tắc nhắc lại, mục của quy tắc mũi bổ sung khi nó tách một mũi ra hoặc làm một mũi có thể là mũi bổ sung, mục của quy tắc cùng sản phẩm khi nó đưa ra cảnh báo đổi loại, mục của quy tắc "trước mang thai" khi nó thêm ghi chú (F05.7). Tạm ngưng quy tắc nhắc lại cũng áp dụng cho mũi nhắc lại có ngày được đối chiếu với quy tắc đó như một phiên bản sau (F05.12), kể cả mũi nhắc lại theo tình trạng lịch sử. Phác đồ dùng trong lần đối chiếu này được tính là phác đồ mà ngày của mũi nhắc lại đã được đối chiếu như một phiên bản sau (F05.1, F05.12). Tạm ngưng quy tắc mũi bổ sung cũng áp dụng cho mục có ngày hiển thị được đối chiếu với quy tắc đó như một phiên bản sau (F05.1, F05.12) khi trong lần đối chiếu đó quy tắc tách một mũi ra hoặc làm một mũi có thể là mũi bổ sung. Tạm ngưng một bệnh → mọi mục của bệnh đó. Các mục này hiện ở ⚪ với nhãn **"Tạm ngưng tính lịch — tham khảo bác sĩ"**, trừ khi một lớp cao hơn ở F05.11 áp dụng (lớp 1 bệnh chỉ thông tin → "Chỉ lưu trữ"; lớp 2 ghi nhận còn hiệu lực → "Đã ghi nhận"). Ô tương ứng trong bảng F06 ghi "Tạm ngưng — hỏi bác sĩ". **Huỷ ngay** email nhắc liên quan.
  - Thao tác tạo một phiên bản mới, **bắt buộc ghi lý do**, và **được miễn** điều kiện xuất bản F11.5 (miễn AI rà soát và kiểm thử) vì chỉ làm gợi ý thận trọng hơn (P1).
  - Khôi phục tính lịch phải đi qua changeset bình thường (đủ điều kiện F11.5).
  - Chỉ admin làm được, trong trang admin; MCP không có quyền này.

### F12 — MCP server cho admin

- **Chỉ admin**, xác thực bằng khóa riêng.
- Phạm vi: **chỉ danh mục và bộ quy tắc**. **Không** truy cập dữ liệu người dùng.
- Công cụ:
  - Đọc danh mục, quy tắc, các phiên bản, changeset, và báo cáo lỗi ở trạng thái **Đã kiểm duyệt** (F11.6).
  - **Tạo / cập nhật changeset** (chỉ ở trạng thái Nháp) chứa thao tác thêm / sửa / xoá.
  - **Thêm** kết quả rà soát vào changeset (không sửa / xoá kết quả đã có).
  - Chạy bộ máy gợi ý trên **hồ sơ giả lập** (ca kiểm thử).
  - So sánh quy tắc với văn bản nguồn.
- Thay đổi **kết quả kỳ vọng** của ca kiểm thử là một thao tác riêng trong changeset, được gắn nhãn "Đổi kỳ vọng kiểm thử" trong diff.
- **Không được**: xuất bản, duyệt, rollback, tạm ngưng tính lịch, đổi trạng thái phát hiện. Các thao tác này chỉ admin làm trong trang admin.

### F13 — AI rà soát đa vai trò

| Vai trò | Kiểm tra |
|---|---|
| Bác sĩ nhi / y học dự phòng | Logic lâm sàng, quy tắc tiêm bù |
| Dược sĩ | Đối chiếu tờ hướng dẫn sử dụng: liều, tuổi tối thiểu / tối đa, khoảng cách mũi |
| Pháp chế y tế | Đối chiếu TT 10/2024, TT 13/2026; nhãn TCMR |
| Kiểm thử dữ liệu (QA) | Tính nhất quán; sinh ca kiểm thử (ví dụ "bé 7 tháng chưa tiêm Rota → quá tuổi bắt đầu") |
| Biên tập nội dung | Văn phong trung lập, không như chỉ định y khoa, dễ hiểu |

- **Thời điểm**: bắt buộc trước mỗi lần xuất bản; khi admin yêu cầu; định kỳ hằng tháng rà soát văn bản mới.
- Kết quả: danh sách phát hiện có **mức độ** (cao / trung bình / thấp) và **nguồn trích dẫn**. Phát hiện không kèm nguồn được hiển thị là "chưa có căn cứ".
- Bất kỳ phát hiện mức **cao** nào ở trạng thái Mở → chặn xuất bản (F11.5).
- AI rà soát **không thay thế** người có chuyên môn (xem §8).

**F13.1 Vòng đời phát hiện**
- Trạng thái: **Mở** → **Đã sửa** (liên kết bản sửa changeset) hoặc **Bác bỏ** (bắt buộc lý do; với mức cao phải kèm nguồn phản bác).
- Chỉ admin đổi trạng thái phát hiện, trong trang admin.

**F13.2 Ca kiểm thử bắt buộc tối thiểu** (QA sinh và duy trì; mọi changeset phải chạy qua)
- Viêm gan B sơ sinh + 6in1 × 3 → ✅, không cảnh báo đổi loại.
- Rota không rõ sản phẩm → phác đồ an toàn nhất (F05.3).
- Rotarix mũi 1 + RotaTeq mũi 2 → chưa hoàn thành, có cảnh báo đổi loại.
- Bé 7 tháng chưa tiêm Rota → không còn trong độ tuổi bắt đầu.
- Mũi tiêm trước tuổi tối thiểu / chưa đủ khoảng cách → không được tính (F05.10).
- Ngày tiêm ước lượng chồng lấn → ⚪ (F04.2).
- Gardasil 9 bắt đầu ở tuổi ước lượng 14–15 → phác đồ 3 mũi, nhãn ước lượng (F05.5).
- Đang mang thai + vaccine sống đến hạn → khối "Hoãn trong thai kỳ", không email (F05.7).
- Hồ sơ "Chưa nhập xong", bé 6 tháng, 0 bản ghi → mọi mốc đến hạn trước thời điểm chọn lựa chọn này là ⚪ "Chưa nhập", không có 🔴, trừ các bệnh chắc chắn đã quá tuổi, vào khối "Không còn trong độ tuổi tiêm" (F03.6, F05.11).
- Hồ sơ "Chưa nhập xong", mốc đến hạn **sau** thời điểm chọn lựa chọn này → tính bình thường (🟠 / 🔴, có email) (F03.6).
- Bé 5 tuần, 6in1 sớm nhất lúc 6 tuần, đến hạn lúc 2 tháng → 🟡 (F05.4).
- Rollback về phiên bản trước lần tạm ngưng → tạm ngưng vẫn giữ (F11.5).
- Người lớn 45 tuổi, lựa chọn 1 hoặc 2, chưa có bản ghi → nút nhanh "Bạn đã từng tiêm chưa?" cho các bệnh còn trong độ tuổi tiêm (ví dụ viêm gan B), không có 🔴 cho tới khi chọn "Chưa tiêm"; các bệnh chắc chắn đã quá tuổi (ví dụ Rota, Hib) vào khối "Không còn trong độ tuổi tiêm" (F03.6, F05.11).
- Người lớn 45 tuổi, lựa chọn 3 "Chưa tiêm mũi nào" → tính bình thường, có thể có 🔴 (F03.6).
- Đã tiêm ≥ 1 mũi, mũi kế tiếp còn hơn 6 tháng → ✅ "Đang theo phác đồ" (F05.4).
- "Đã có miễn dịch" cho uốn ván → không cho chọn (F04.6).
- Khoảng đệm 0: hôm nay = ngày đến hạn → 🟠; hôm nay = ngày đến hạn + 7 ngày → 🔴 (F05.4).
- Chưa tiêm mũi nào, mốc đầu tiên còn hơn 6 tháng → khối "Chưa tới lịch tiêm", không email (F05.4a).
- Phác đồ có tuổi tối đa hoàn thành và một mốc tính từ mũi đầu rơi vào sau tuổi đó (ví dụ tuổi tối đa hoàn thành 20 tuổi, mũi 2 vào mũi đầu + 12 tháng, mũi 1 lúc 19 tuổi 7 tháng) → 🟠 "hạn chót", `DUE_CAPPED_BY_MAX_AGE`, không bao giờ 🔴; cùng ca đó với ngày sinh chỉ có tháng/năm thì dùng đầu già (F05.4b). Đây là dữ liệu đầu vào kiểm thử, không phải giá trị y khoa.
- RotaTeq mũi 1 lúc 14 tuần, hôm nay 29 tuần → mũi 2 vẫn hiện, `SERIES_MAY_NOT_COMPLETE` (F05.4b).
- Rotarix mũi 1 + RotaTeq mũi 2 tiêm sau tuổi tối đa hoàn thành của Rotarix (trước giới hạn của RotaTeq) → ⚪ `MIXED_PRODUCTS` (F05.3, F05.10).
- Bộ quy tắc có các phương án thay thế với số mũi khác nhau trong một phác đồ → bị kiểm tra bộ quy tắc từ chối (F05.2).
- Rotarix mũi 1 lúc 16 tuần 4 ngày → ⚪ `DOSE_AFTER_MAX_AGE` (F05.10).
- HPV mũi 1 có ngày, mũi 2 mức 4, mũi 3 có ngày và có cách đặt khả thi → ✅ ước lượng, `INTERVAL_UNVERIFIABLE`; không có cách đặt khả thi → ⚪ `DOSE_INVALID` (F05.10).
- Không có ngày sinh, đã tiêm sởi mũi 1 → mũi 2 đến hạn = mũi 1 + 9 tháng, ước lượng (F05.5).
- Ngày sinh chỉ có năm, nằm vắt qua ranh giới HPV 9–14 / 15–45 tuổi, chưa tiêm mũi nào → mỗi đầu dùng nhóm tuổi bắt đầu của riêng nó (F05.5).
- Trẻ 3 tuổi có một mũi Rota ở mức 4 → khối "Không còn trong độ tuổi tiêm" (F05.11).
- "Chưa nhập xong", đã nhập 1 trong 3 mũi ho gà → vẫn "Chưa nhập xong", mũi 2 vẫn là ⚪ "Chưa nhập" (F03.6).
- Chọn "Không nhớ thời nhỏ" cho trẻ dưới 1 tuổi; một mốc thơ ấu đến hạn sau thời điểm đó → tính bình thường (F04.5).
- Sản phẩm ngoài danh mục, phác đồ đủ theo danh mục → ✅ kèm `PRODUCT_NOT_IN_CATALOG` (F05.3).
- Ngày sinh chỉ có tháng/năm, một đầu 🟡 và đầu kia "Chưa tới lịch tiêm" → không phải ⚪ (F05.5).
- "Đã có miễn dịch" cho một bệnh đã có mũi tiêm → "Đã ghi nhận" (F04.6).
- Hết khung mùa của mũi nhắc lại theo mùa mà chưa tiêm → sang mùa sau, không bao giờ 🔴 (F05.12).
- Đang mang thai, cùng một bệnh có cả sản phẩm vaccine sống và không sống → chỉ liệt kê các sản phẩm không phải vaccine sống (F05.7).

---

## 5. Mô hình dữ liệu khái niệm

> Mức khái niệm để SAD chi tiết hoá; không phải schema.

```
── Dữ liệu người dùng ───────────────────────────────────────────────────────────
Account ──< ProfileMembership >── Profile
              (role, is_self,        ├──< DoseRecord ──< DoseRecordDisease >── Disease
               notify_enabled)       │     (product_id tuỳ chọn, tên sản phẩm tự do,      (số thứ tự mũi
                                     │      ngày + độ chính xác, nơi tiêm, số lô,           theo bệnh)
                                     │      ghi chú, nguồn bản ghi = "tự nhập")
                                     ├──< DiseaseDeclaration (bệnh, ngày tạo,
                                     │      loại = về lịch sử: chưa rõ / đã xác nhận chưa tiêm
                                     │      | ghi nhận: đã có miễn dịch / bác sĩ khuyên không tiêm /
                                     │        hoãn đến ngày / chọn không tiêm)
                                     ├── PregnancyStatus (đang mang thai + ngày dự sinh / dự định, ngày bật cờ)
                                     └── (biệt danh, ngày sinh + độ chính xác, giới tính,
                                          tình trạng lịch sử = chưa nhập xong / không nhớ thời nhỏ / chưa tiêm / đã nhập xong,
                                          kèm thời điểm chọn)

── Danh mục & quy tắc (toàn bộ thuộc một RuleSetVersion) ─────────────────────────
RuleSetVersion ──< Disease (tính lịch / chỉ thông tin / chỉ thông tin trong thai kỳ; được cân nhắc trong thai kỳ), Product (thuộc tính vaccine sống), ProductDisease,
                   Series (bắt buộc gắn bệnh; sản phẩm tuỳ chọn; khoảng tuổi bắt đầu — bắt buộc khi một cặp (bệnh, sản phẩm)
                           có nhiều phác đồ; giai đoạn; tuổi tiêm bù tuỳ chọn; phương án thay thế, cùng số mũi)
                     ──< Dose rule (mốc khuyến cáo, tuổi tối thiểu / tối đa, khoảng cách tối thiểu từ mũi trước /
                                    mũi đầu, khoảng đệm, dung sai),
                   Rule (cấp bệnh: nhắc lại định kỳ — mỗi N tháng hoặc theo khung mùa, hành vi khi mũi cuối
                         không rõ; trước mang thai; mũi bổ sung được phép; yêu cầu cùng sản phẩm;
                         mỗi quy tắc có thời gian hiệu lực tuỳ chọn),
                   TCMR label (sản phẩm × nhóm đối tượng, hiệu lực từ–đến, ghi chú phạm vi),
                   Citation ──> SourceDocument (vị trí cụ thể: điều / khoản / trang),
                   ProviderOffering ──> Provider (VNVC, Long Châu)   [MVP: chỉ URL]
                   + ghi chú thay đổi
Changeset (phiên bản gốc, trạng thái) ──< Revision ──< ChangeOperation (thêm / sửa / xoá mềm)
                                                   ──< AIReviewFinding (vai trò, mức độ, nguồn, trạng thái)
                                                   ──< TestRun ──> TestCase (hồ sơ giả lập, kết quả kỳ vọng)

── Khác ──────────────────────────────────────────────────────────────────────────
FeedbackReport (không gắn account / profile), Notification, EmailDispatch (mũi × ngày đến hạn × mốc đã gửi),
ConsentRecord (loại, phiên bản văn bản, thời điểm, cấp tài khoản hoặc cặp tài khoản–hồ sơ, đồng ý / rút),
DisclaimerAcceptance (phiên bản), RuleSuspension (phác đồ / quy tắc / bệnh, lý do — mang sang mọi phiên bản sau, kể cả phiên bản tạo bởi rollback, cho tới khi khôi phục qua changeset), AuditLog (chỉ ghi thêm)
```

Các điểm then chốt:
- `Profile` là **thực thể độc lập**, không thuộc trực tiếp về `Account`. Quan hệ qua `ProfileMembership`.
- `is_self` ("Tôi") và cài đặt nhắc lịch nằm ở **membership**, không nằm ở `Profile` — vì "Tôi" là quan hệ giữa người dùng và hồ sơ.
- Mọi dữ liệu y tế (`DoseRecord`, `PregnancyStatus`, cờ…) gắn với `profile_id`, **không bao giờ** gắn với `account_id`.
- Mũi tiêm gắn với **bệnh** qua `DoseRecordDisease` (bắt buộc ≥ 1); sản phẩm là tuỳ chọn.
- `DiseaseDeclaration` có hai loại với thứ tự ưu tiên khác nhau (F04.6): khai báo **về lịch sử** nhường cho mũi tiêm của bệnh và được ưu tiên hơn tình trạng lịch sử; khai báo **ghi nhận** thắng khi còn hiệu lực, kể cả khi đã có mũi tiêm. Ngày tạo giới hạn các mốc mà khai báo "chưa rõ" áp dụng (F04.2).
- Tính năng nhắc lịch bổ sung ngày hỏi lại khai báo và ngày xác nhận lại tình trạng mang thai (F08.1).
- Gợi ý luôn tham chiếu `RuleSetVersion` đã dùng để tính.
- Mỗi thực thể danh mục có **ID ổn định, không tái sử dụng** qua các phiên bản, để mũi tiêm của user luôn tham chiếu được.
- Ngày sinh và ngày tiêm luôn lưu **kèm độ chính xác**.
- Dữ liệu người dùng xoá cứng; danh mục & quy tắc xoá mềm.

---

## 6. Thiết kế cho mở rộng

| Tính năng tương lai | Chuẩn bị trong MVP |
|---|---|
| **Giá & đồng bộ giá** | `Provider` và `ProviderOffering` đã có; sau này thêm `PriceSnapshot` (giá, loại giá — lẻ / đặt trước / gói, ngày ghi nhận, nguồn) gắn vào `ProviderOffering`. Nguồn dữ liệu giá phải là một lớp thay được (nhập tay → nguồn tự động khi được phép) |
| **Web push** | Mô hình thông báo tách "nội dung" khỏi "kênh gửi"; cài đặt đã có mục "Thông báo đẩy — Sắp có" |
| **Chia sẻ hồ sơ** | `ProfileMembership` nhiều-nhiều với `role` (MVP chỉ `owner`; sau thêm `editor`, `viewer`) |
| **Chuyển hồ sơ sang tài khoản khác** | Chỉ là thay đổi `ProfileMembership` (thêm owner mới, gỡ owner cũ). Dữ liệu y tế không phải di chuyển vì gắn với `profile_id` |
| **Tách hồ sơ thành tài khoản riêng** | Tạo `Account` mới (qua lời mời email) + chuyển membership như trên; `is_self` đặt trên membership của tài khoản mới |
| **Đồng thuận khi chuyển / tách** | `ConsentRecord` theo cặp (account, profile) **đã có từ MVP** (F03.5); tài khoản mới chỉ cần ghi bản đồng ý của mình |
| **Nhật ký sở hữu** | `AuditLog` ghi mọi thay đổi membership |
| **Đăng nhập Google** | Tài khoản định danh bằng email; phương thức đăng nhập là thành phần tách rời |
| **OCR ảnh sổ, đồng bộ VNeID** | `DoseRecord` có trường "nguồn bản ghi" (tự nhập / OCR / đồng bộ) |
| **Bệnh nền, du lịch, nghề nghiệp** | Bộ máy quy tắc nhận tập "điều kiện" mở rộng được (MVP chỉ có mang thai / dự định mang thai) |
| **Tiếng Anh** | Nội dung danh mục / quy tắc tách khỏi giao diện để dịch được |
| **Sao lưu bộ quy tắc qua git** (ưu tiên cao, sau MVP) | Endpoint xuất mọi phiên bản / changeset / phát hiện (không có dữ liệu cá nhân); GitHub Action hằng ngày commit vào `rules-data/`; lệnh khôi phục (SAD §14) |

---

## 7. Dữ liệu khởi tạo

1. **Sổ tiêm chủng VNVC (bản in)** — AI chép thành dữ liệu có cấu trúc → các vai trò AI kiểm tra chéo → admin duyệt.
2. **TT 10/2024/TT-BYT** và **TT 13/2026/TT-BYT** — đối chiếu nhãn TCMR; bổ sung phế cầu, HPV. Lịch tiêm chi tiết PCV / HPV trong phụ lục TT 13/2026 **(CHƯA KIỂM CHỨNG)**.
3. **Tờ hướng dẫn sử dụng** — cho Qdenga, Shingrix, RSV (không có trong sổ) và phác đồ từng sản phẩm.
4. **Dại, tả** — chỉ hiển thị thông tin, không tính lịch.
5. Khi sổ VNVC khác văn bản Bộ Y tế → **văn bản Bộ Y tế được ưu tiên** và ghi chú khác biệt.

---

## 8. Rủi ro & cách giảm thiểu

| Rủi ro | Mức | Giảm thiểu |
|---|---|---|
| **Sai quy tắc y khoa** (liều, khoảng cách, tuổi) | Cao nhất | Nguyên tắc P1; trích nguồn; AI rà soát 5 vai trò + ca kiểm thử; chặn xuất bản khi có lỗi cao; nút báo sai; miễn trừ trách nhiệm 4 tầng; khuyến nghị một lần bác sĩ / dược sĩ kiểm tra trước khi public |
| **Bảo vệ dữ liệu cá nhân** | Trung bình | Luật BVDLCN 91/2025 và Nghị định 356/2025 áp dụng theo việc xử lý dữ liệu, không theo mục đích lợi nhuận; chưa thấy miễn trừ cho cá nhân **(CHƯA KIỂM CHỨNG)**. Giảm thiểu: thu thập tối thiểu (P4), đồng ý tách mục, xoá được, mã hoá, không đưa dữ liệu user cho AI/MCP |
| **Dữ liệu lỗi thời** (thông tư mới, sản phẩm mới) | Trung bình | AI rà soát văn bản mới hằng tháng; hiển thị ngày cập nhật bộ quy tắc |
| **User bỏ đi** (mũi tiêm cách nhau hàng tháng / năm) | Trung bình | Email nhắc gộp theo tài khoản; không dội cảnh báo đỏ (P5) |
| **AI rà soát sai một cách tự tin** | Trung bình | AI không có quyền xuất bản; admin duyệt mọi changeset; phát hiện phải kèm nguồn |

---

## 9. Ra mắt

- **Beta kín** theo lời mời (vài chục gia đình quen biết): AI rà soát + admin duyệt là đủ.
- **Public**: khuyến nghị thêm một lần bác sĩ hoặc dược sĩ kiểm tra bộ quy tắc, các câu chữ của một gợi ý (F05.13), câu chữ của trang gợi ý (F05.14), của các nút nhanh và việc tự thoát (F03.6), của các cảnh báo sau khi lưu (F04.4) và của trang một bệnh (F04.6). Chủ dự án quyết định thời điểm.

---

## 10. Việc chuyển sang SAD

Các chủ đề SAD cần quyết định (không thuộc tài liệu này):
- Kiến trúc tổng thể, công nghệ front-end / back-end, hosting (trong nước hay nước ngoài).
- Lưu trữ dữ liệu khách trên trình duyệt và cơ chế chuyển lên tài khoản.
- Thiết kế bộ máy quy tắc (biểu diễn quy tắc, đánh giá, kiểm thử, phiên bản).
- Dịch vụ gửi email, lịch gửi nhắc.
- Kiến trúc MCP server và luồng AI rà soát.
- Bảo mật, mã hoá, xác thực admin / MCP.

---

## Phụ lục A — Nhật ký quyết định

| # | Quyết định |
|---|---|
| Q1, Q27, Q43, Q44 | Một tài khoản nhiều hồ sơ; hỗ trợ người dùng cá nhân; giao diện tự suy ra từ số hồ sơ; hồ sơ "Tôi" tuỳ chọn |
| Q2 | Công cụ tham khảo, có miễn trừ trách nhiệm, trích nguồn |
| Q3 | Không đồng bộ lịch sử từ VNeID / tài khoản chuỗi; user tự nhập |
| Q4, Q18, Q19 | Giá bỏ khỏi MVP; thiết kế sẵn để thêm giá VNVC + Long Châu sau |
| Q5 | Phi lợi nhuận |
| Q6 | Gợi ý theo tuổi, giới, lịch sử, khoảng cách, tiêm bù + cờ mang thai |
| Q7, Q22 | Chế độ khách; chỉ đăng nhập email OTP |
| Q8, Q29, Q45 | Không web push; trung tâm thông báo + email nhắc 7 ngày / 1 ngày, gộp theo tài khoản, bật / tắt theo hồ sơ |
| Q9 | Web mobile-first, tiếng Việt, PWA cơ bản |
| Q10 | Độ chính xác ngày tiêm 5 mức, tính theo hướng an toàn |
| Q11 | Chọn bệnh trước, sản phẩm tuỳ chọn, hỗ trợ mũi phối hợp |
| Q12 | Gợi ý lai theo bệnh / sản phẩm, cảnh báo đổi hãng |
| Q13 | 5 nhóm kết quả, nhãn TCMR / Dịch vụ (không hiển thị giá) |
| Q14 | Dữ liệu y khoa do admin duyệt, có phiên bản và nguồn |
| Q15 | Chưa chia sẻ hồ sơ; data model nhiều-nhiều |
| Q16 | Bản in lịch sử tiêm |
| Q17, Q36 | Tên tạm: VaxBook (đã có app trùng tên ở Nam Phi; vaxbook.com đã có người đăng ký) |
| Q20 | Không hỏi tỉnh; ghi chú TCMR có thể chưa triển khai tại địa phương |
| Q21 | TCMR (11 bệnh TT 10/2024 + phế cầu + HPV) + vaccine dịch vụ phổ biến được tính lịch; RSV chỉ thông tin |
| Q23 | Cờ mang thai có ngày dự sinh, tự hết hạn |
| Q24 | Chuyển dữ liệu khách sang tài khoản; xoá từng hồ sơ |
| Q25 | Vận hành cá nhân; beta kín trước |
| Q26, Q33, Q34, Q39 | MCP cho admin: thêm / sửa / xoá qua changeset; AI rà soát 5 vai trò; admin duyệt và xuất bản |
| Q28 | "Không nhớ lịch sử thời nhỏ" → nhóm "Nên hỏi bác sĩ hoặc xét nghiệm" |
| Q30 | Danh mục không giá, có link VNVC / Long Châu |
| Q31, Q40 | Dữ liệu khởi tạo từ sổ VNVC; văn bản Bộ Y tế được ưu tiên khi khác biệt |
| Q32 | Bảng theo độ tuổi công khai + cá nhân hoá; danh sách trên mobile |
| Q35 | Public khuyến nghị thêm một lần chuyên gia kiểm tra |
| Q37 | Thu thập tối thiểu: email, biệt danh, ngày sinh (4 mức), giới tính (tuỳ chọn); không ảnh |
| Q38 | Miễn trừ trách nhiệm 4 tầng, trang "Về dữ liệu", nút "Báo sai dữ liệu" |
| Q42 | Xử lý ngày sinh / giới tính không đầy đủ |
| (sau Q45) | Thiết kế sẵn tách hồ sơ thành tài khoản riêng / chuyển hồ sơ sang tài khoản khác |
| Rà soát 1 | 13 chỉnh sửa trực tiếp (định nghĩa ngày đến hạn, phác đồ an toàn nhất, mũi không hợp lệ, vòng đời changeset, email…) |
| Q46 | Câu hỏi tình trạng lịch sử khi tạo hồ sơ; "Chưa nhập xong" hiện ⚪; người lớn có nút nhanh "Bạn đã từng tiêm chưa?" |
| Q47 | Khối ngoài 5 nhóm: "Không còn trong độ tuổi tiêm", "Chỉ lưu trữ", "Đã ghi nhận"; mũi > 6 tháng vào ✅ "Đang theo phác đồ" |
| Q48 | Email "Bạn đã tiêm chưa?" một lần vào ngày thứ 7 sau hạn |
| Q49 | Ghi nhận theo bệnh: miễn dịch / bác sĩ khuyên không tiêm / hoãn / chọn không tiêm |
| Q50 | Không đồng ý lưu → chế độ khách; rút đồng ý → xoá dữ liệu server, giữ tài khoản; mục "Quyền riêng tư" |
| Q51 | Van an toàn "Tạm ngưng tính lịch" cho admin |
| Q52 | Đổi email, tải dữ liệu của tôi, không khôi phục thủ công |
| Q53 | Xác nhận đồng ý theo hồ sơ cho người lớn khác; xác nhận chung cho trẻ em |
| Rà soát hồi quy | 7 chỉnh sửa (khoảng trống 🟠/🟡, rollback giữ tạm ngưng, mốc thời gian của "Chưa nhập xong", trạng thái "đã xác nhận chưa tiêm"…) |
| Q54 | Nút nhanh "Bạn đã từng tiêm chưa?" cho người lớn ở lựa chọn 1 và 2; lựa chọn 3 tính bình thường |

---

## Phụ lục B — Thay đổi v1.1 (2026-11-10, theo SAD)

| # | Thay đổi | Nguồn |
|---|---|---|
| B1 | Thuật ngữ: `ProfileDiseaseStatus` / "trạng thái bệnh" → `DiseaseDeclaration` / "khai báo theo bệnh"; thêm Assessment, Bucket, Block, Next dose | GLOSSARY.md, SAD Q7, Q15 |
| B2 | F01.4, F10.2: beta không có bản sao lưu; nói rõ trên trang "Về dữ liệu" | SAD Q22, Q31, ADR-0007 |
| B3 | F11.8: đối tượng tạm ngưng là Series, Rule hoặc Disease | SAD Q8 |
| B4 | §6: thêm "Sao lưu bộ quy tắc qua git" (ưu tiên cao, sau MVP) | SAD Q30 |
| — | 13 khoảng trống ngữ nghĩa bộ máy gợi ý do prototype phát hiện (SAD §5.6 B1–B13) **đã được chốt ở v1.2** (Phụ lục C) | SAD §5.6 |

---

## Phụ lục C — Thay đổi v1.2 (2026-11-11, ngữ nghĩa bộ máy gợi ý)

Các quyết định EQ1–EQ27 từ buổi chốt ngữ nghĩa bộ máy gợi ý (chủ dự án đã duyệt). Đánh số EQ để không trùng với Q1–Q54 (Phụ lục A) và B1–B4 (Phụ lục B). Khi một mục sau làm rõ một mục trước, mục sau được ưu tiên.

| # | Quyết định (tóm tắt) | Chốt SAD §5.6 | Mục đặc tả thay đổi |
|---|---|---|---|
| EQ1 | Ngày quá hạn = ngày đến hạn + max(khoảng đệm, 7 ngày); 7 ngày là hằng số hiển thị của bộ máy; 🟠 vào đúng ngày đến hạn, 🔴 từ ngày đến hạn + 7; mũi bị giới hạn không bao giờ 🔴 | B1 | F05.2, F05.4, F08 |
| EQ2 | Chưa tiêm mũi nào và mũi 1 đến hạn sau hơn 6 tháng → khối mới "Chưa tới lịch tiêm": thu gọn, không tô đỏ, không email, không tính mức độ cần chú ý | B2 | F03.4, F05.4, F05.4a, F08 |
| EQ3 | Ngày đến hạn sau tuổi tối đa → `DUE_CAPPED_BY_MAX_AGE` (được thay bằng EQ15) | B3a | F05.4b |
| EQ4 | Phác đồ không còn hoàn thành kịp → `SERIES_MAY_NOT_COMPLETE`, chỉ mang tính thông tin (được thay bằng EQ15) | B3b | F05.4b |
| EQ5 | Mọi phương án thay thế trong một phác đồ phải có cùng số mũi (kiểm tra bộ quy tắc); nếu không: tách phác đồ theo sản phẩm / khoảng tuổi bắt đầu không chồng lấn, chọn một phương án, hoặc không tính lịch | B4 | F05.2, F05.4a |
| EQ6 | Thứ tự gộp: phương án thay thế trong từng phác đồ → ngày muộn nhất giữa các phác đồ ứng viên → giới hạn tuổi tối đa | B5 | F05.3, F05.4a |
| EQ7 | Mũi tiêm sau tuổi tối đa → ⚪ `DOSE_AFTER_MAX_AGE`, không được tính; vi phạm ở một đầu → `DOSE_POSSIBLY_INVALID`; kiểm tra theo từng ứng viên; khoảng ngày mức 2–3 giới hạn tới hôm nay cho xếp thứ tự, kiểm tra và tính mũi kế tiếp | B7a | F04.2, F05.10 |
| EQ8 | Mũi sau một mũi mức 4 / mũi ngầm định: bỏ qua khoảng cách tới mũi trước không có ngày, mũi được tính, ước lượng, `INTERVAL_UNVERIFIABLE`; không bao giờ kiểm tra mũi j so với j−2 | B7b | F04.2, F05.10 |
| EQ9 | Không có ngày sinh (được thay bằng EQ19) | B8 | F05.5 |
| EQ10 | Chưa tiêm mũi nào: mỗi đầu khoảng ngày sinh dùng nhóm tuổi bắt đầu của riêng nó; quy tắc "nhiều mũi hơn" chỉ khi đã có mũi tiêm | B9 | F05.3, F05.5 |
| EQ11 | Chắc chắn đã quá tuổi thắng ⚪ do mức 4 | B10 | F04.2, F05.11 |
| EQ12 | "Chưa nhập xong" thoát bằng nút hoặc khi không còn đánh giá nào là `NOT_ENTERED` (theo từng mốc); bộ máy trả về các bệnh còn chờ nhập | B11 | F03.6 |
| EQ13 | "Không nhớ lịch sử thời nhỏ" chỉ áp dụng cho các mốc thơ ấu đến hạn trước thời điểm chọn | B12 | F04.5 |
| EQ14 | Sản phẩm khả dĩ = danh mục, kể cả sản phẩm đã ngừng; mũi ngoài danh mục mà phác đồ đủ theo danh mục → ✅ ước lượng, `PRODUCT_NOT_IN_CATALOG` | B13 | F05.3, F05.4 |
| EQ15 | Giới hạn tuổi tối đa thống nhất: hạn chót L / L_k ở đầu già, L nhỏ nhất giữa các ứng viên, áp dụng sau bước gộp; mũi bị giới hạn 🟠 "hạn chót", không bao giờ 🔴; `SERIES_MAY_NOT_COMPLETE`; mở rộng khối quá tuổi; đồng bộ F06 chỉ cho trạng thái dựa trên tuổi | B3, B6 | F05.3, F05.4, F05.4a, F05.4b (mới), F06, F08 |
| EQ16 | Ứng viên không thống nhất về tuổi tối đa: `MIXED_PRODUCTS` khi mọi mũi đều có tên sản phẩm, `CHECK_PRODUCT_NAME` chỉ khi có sản phẩm không rõ | B6 | F05.3, F05.10 |
| EQ17 | So sánh hai đầu: khác biệt chỉ về khoảng cách (khối / 🟡 / ✅ đang theo phác đồ) không phải kết quả khác nhau; ngày theo tuổi tối thiểu lấy từ đầu muộn hơn, giới hạn tuổi tối đa lấy từ đầu già; đầu muộn hơn không vượt quá hôm nay | — (SAD §5.3 bước 4) | F05.5 |
| EQ18 | Tên khối và nhãn mục cho "Chưa tới lịch tiêm"; mục vaccine sống của hồ sơ đang mang thai hiện "sau sinh — hỏi bác sĩ" | — (làm rõ B2) | F05.4a, F05.7 |
| EQ19 | Không có ngày sinh: chỉ thay các mốc tính từ ngày sinh, giữ khoảng cách giữa các mốc; bỏ kiểm tra theo tuổi, giữ kiểm tra khoảng cách; các trường hợp `NO_BIRTH_DATE` | B8 | F05.5 |
| EQ20 | Mũi mức 4 / mũi ngầm định: có số thứ tự thì nằm đúng số đó, không có số thì không có vị trí; chỉ bỏ qua khoảng cách tới mũi trước; không có cách đặt khả thi → `DOSE_INVALID`; ngày thay thế cho mũi đầu `FIRST_DOSE_DATE_ASSUMED`; luôn ước lượng | — (làm rõ B7b) | F04.1, F04.2, F05.10 |
| EQ21 | Thứ tự ưu tiên tám tầng; chắc chắn đã quá tuổi thắng mặc định theo lịch sử, ⚪ do mức 4 và (có điều kiện) tính hợp lệ của mũi | B10 (bổ sung SAD §5.3 bước 10) | F03.6, F04.5, F05.4, F05.11 (mới) |
| EQ22 | Chi tiết tự động thoát: danh sách chờ nhập tính trước tạm ngưng / mang thai; chỉ xét sau khi user lưu; không có ngày sinh → chỉ bằng nút; thiếu thời điểm là đầu vào không hợp lệ | — (làm rõ B11) | F03.6, F05.1 |
| EQ23 | Hai loại khai báo theo bệnh: về lịch sử (nhường cho mũi tiêm) và ghi nhận (thắng khi còn hiệu lực); hết hạn hoãn thì quay lại kèm banner; "chọn không tiêm lúc này" chờ lần hỏi lại; mốc cắt của mức 5 theo ngày tạo | — (sửa SAD §5.6 bảng C) | F03.6, F04.2, F04.6, §5 |
| EQ24 | Nhắc lại định kỳ: bắt đầu sau phác đồ cơ bản, số thứ tự tiếp nối; công thức mỗi N tháng và theo mùa; theo mùa không bao giờ 🔴; bệnh chỉ có nhắc lại = phác đồ một mũi + nhắc lại; mũi cuối không rõ theo quy tắc | — | F05.2, F05.4, F05.12 (mới), F08, §5 |
| EQ25 | Mang thai: loại sản phẩm vaccine sống khỏi danh sách; quy tắc trước mang thai chỉ thêm ghi chú; ghi chú sau sinh kéo dài 3 tháng; `LIVE_VACCINE_BEFORE_PREGNANCY` | — | F05.3, F05.7 |
| EQ26 | Mũi hợp lệ theo quy tắc tại ngày tiêm hoặc hôm nay; mũi kế tiếp dùng quy tắc hôm nay; `NO_SERIES_IN_EFFECT`; bắt buộc tuổi bắt đầu khi một cặp (bệnh, sản phẩm) có nhiều phác đồ; `catchUpAfterAge` tuỳ chọn → `CATCH_UP_ASK_DOCTOR`; v1.3 thêm trạng thái ⚪ `RULE_CHANGE_PENDING` cho phiên bản quy tắc sau (Phụ lục D) | — | F05.1, F05.2, F05.10, §5 |
| EQ27 | Làm rõ câu chữ: hằng số hiển thị không cần trích nguồn; dung sai chỉ dùng khi kiểm tra; bất kỳ phương án thay thế nào cũng xác nhận được mũi; yêu cầu cùng sản phẩm là quy tắc cấp bệnh và cảnh báo đổi loại cần ≥ 2 sản phẩm đã biết; giải thích phác đồ an toàn nhất liệt kê từng phác đồ; kiểm tra đầu vào tách riêng, `INVALID_DATE` | — | F04.3, F05.1, F05.2, F05.3, F05.10, §5 |

Ghi chú:
- EQ3, EQ4 và EQ9 chỉ được giữ để truy vết: EQ3 và EQ4 được thay bằng EQ15, EQ9 được thay bằng EQ19.
- EQ21 đặt "chắc chắn đã quá tuổi" (tầng 5) trên các mặc định theo tình trạng lịch sử (tầng 6), đảo ngược thứ tự trước đây "NOT_ENTERED trước tuổi tối đa" (SAD v1.0 §5.3 bước 7; nay là SAD §5.3 bước 10).
- F13.2 được thêm các ca kiểm thử liệt kê cho EQ1–EQ25, và hai ca hiện có được viết lại ("≥ 1 mũi đã tiêm" cho ✅ "Đang theo phác đồ"; các bệnh quá tuổi cho người lớn 45 tuổi).

---

## Phụ lục D — Thay đổi v1.3 (2026-12-10, làm rõ bộ máy gợi ý)

Các điểm làm rõ mà các lát bộ máy gợi ý S2–S7 đưa ra so với v1.2 (SAD §17 mục 6–16) và các quyết định của các issue sau S8 #53, #56, #62, #63 và #64 (SAD §17 mục 15–18 đã sửa, và các kiểm tra bộ quy tắc của #63), được áp dụng qua issue #66. Khi một mục sau làm rõ một mục trước, mục sau được ưu tiên.

| # | Thay đổi (tóm tắt) | Nguồn | Mục đặc tả thay đổi |
|---|---|---|---|
| D1 | Ngày tiêm ngoài phạm vi, sau hôm nay, trước ngày sinh, ngày mức 4 mà có giá trị, hoặc sản phẩm không có trong phiên bản bộ quy tắc → ⚪ cho các bệnh của bản ghi với lý do riêng, là ⚪ do dữ liệu (tầng 7) | SAD §17 mục 6, 7; #13, #14 | F05.1, F05.11 |
| D2 | Ngày ước lượng: chồng lấn chỉ giải quyết được khi mọi mũi chồng lấn có số thứ tự user nhập; mũi mức 4 không có số thứ tự lấp chỗ trống trước khi suy ra mũi ngầm định; vi phạm ở một đầu là `DOSE_POSSIBLY_INVALID` kể cả khi số thứ tự đã giải quyết chồng lấn; hai đầu khoảng ngày sinh không bao giờ khác nhau chỉ vì các ngày | SAD §17 mục 7; #13 | F04.1, F04.2, F05.5, F05.10 |
| D3 | Sản phẩm: `ALTERNATIVE_PLANS` một lần cho mỗi phác đồ ứng viên ở mũi kế tiếp; sản phẩm không liệt kê bệnh và mũi ngầm định được tính là không rõ sản phẩm; phác đồ của sản phẩm đã ngừng chỉ là phương án dự phòng khi chưa tiêm mũi nào; sản phẩm đã ngừng không phải là sản phẩm ngoài danh mục | SAD §17 mục 8; #14 | F04.1, F05.3, F11.3 |
| D4 | Nhóm tuổi bắt đầu: mũi nào là mũi 1, khoảng trống giữa các nhóm, khi hoà, không có ngày sinh, chia khoảng con khi chưa tiêm mũi nào, khi nào gợi ý là "Nhập ngày sinh đầy đủ", mũi ngầm định giới hạn theo phác đồ dài nhất, ý nghĩa của khối quá tuổi khi chưa tiêm mũi nào, cách đặt mũi không có ngày | SAD §17 mục 9; #23 | F04.1, F05.4a, F05.5, F05.10 |
| D5 | Tuổi tối đa: là giới hạn loại trừ; khi nào các ứng viên không thống nhất; sản phẩm không rõ và có tên cho lý do; cận trên của nhóm tuổi cuối giới hạn mũi 1; mũi không có ngày kiểm tra tại ngày sớm nhất; phác đồ không bao giờ bắt đầu được bị từ chối, trường hợp không chắc chắn được cảnh báo | SAD §17 mục 10; #15 | F05.2, F05.3, F05.4b, F05.5, F05.10 |
| D6 | Hạn chót: L_k theo ngày sớm nhất của các mũi còn lại; giới hạn lấy từ đầu già ở mọi ngày được xét; mũi không còn kịp đủ phác đồ bị giới hạn tại ngày cuối cùng của nó và không bao giờ 🔴; mỗi ứng viên quá tuổi theo giới hạn riêng; phương án vượt giới hạn bị loại; ⚪ `OUT_OF_AGE_UNCERTAIN` khi chỉ quá tuổi tính từ các ngày tiêm muộn hơn có thể | SAD §17 mục 11; #28 | F05.4a, F05.4b, F05.5, F05.11 |
| D7 | Mục tiêu tiếp cận WCAG 2.2 mức AA; màu sắc không bao giờ là tín hiệu duy nhất | SAD §17 mục 12 | §3.1 |
| D8 | Thời gian hiệu lực là nửa mở; quy tắc có hiệu lực tại ngày tiêm; mũi kế tiếp được đối chiếu với các phiên bản quy tắc sau bắt đầu vào hoặc trước ngày quá hạn của nó, với trạng thái mới ⚪ `RULE_CHANGE_PENDING`; khi chưa tiêm mũi nào, hạn chót chỉ lấy từ ứng viên của các sản phẩm được liệt kê; tiêm bù thay cho mọi mũi kế tiếp đã lên lịch và xét theo F, ngày muộn hơn giữa hôm nay và ngày sớm nhất được phép tiêm; dung sai tính bằng ngày hoặc tuần; `NO_SERIES_IN_EFFECT` kể cả sau khi một phác đồ đã đủ hết hiệu lực | SAD §17 mục 13; #29, #36; Q124 (a), Q142 | F05.1, F05.2, F05.3, F05.4b, F05.5, F05.10, F05.11, Phụ lục C (EQ26) |
| D9 | Tình trạng lịch sử: thời điểm là một ngày lịch và "trước" là trước hẳn; lựa chọn 2 cần thời điểm; người lớn là từ 18 tuổi ở ngày sinh muộn nhất; lựa chọn 2 bỏ qua phác đồ giai đoạn người lớn và các bệnh có bản ghi hoặc khai báo; tạm ngưng phác đồ chỉ áp dụng cho các mục của chính nó; chỉ thông tin là thuộc tính của bệnh | SAD §17 mục 14; #16 | F03.6, F04.5, F05.1, F05.2, F11.8, §5 |
| D10 | Mũi bổ sung: mũi có thể là mũi bổ sung được tính theo cả hai cách, ⚪ `DOSE_POSSIBLY_EXTRA` khi kết quả khác nhau; nhắc lại: ngày đến hạn "mỗi N tháng" không bao giờ trước ngày sớm nhất, khung mục tiêu theo mùa, không có sản phẩm, không có kết luận tiêm bù hay tuổi tối đa, mỗi ngày một quy tắc nhắc lại, lịch sử không rõ chỉ tính cho người chắc chắn là người lớn; phạm vi tạm ngưng quy tắc; "Đã có miễn dịch" bị chặn bất kể thời gian hiệu lực của quy tắc | SAD §17 mục 15; #17, #56; Q132 (a) | F04.3, F04.6, F05.2, F05.12, F11.8 |
| D11 | Mang thai: cờ được coi là bật tới ngày dự sinh; RSV chỉ lưu trữ ngoài thai kỳ; mục vaccine sống; khi đang mang thai các ngày được tính không dùng phác đồ vaccine sống; "sau sinh — hỏi bác sĩ" theo từng ngày sinh, lý do `POSTPARTUM_ASK_DOCTOR`, kết thúc khi có mũi chắc chắn sau ngày dự sinh; khoảng xét của `LIVE_VACCINE_BEFORE_PREGNANCY` kéo tới hôm nay; ghi chú trước mang thai chỉ khi có mũi kế tiếp; bộ máy không đọc giới tính | SAD §17 mục 16; #18, #64; Q134 (a), Q138 (a) | F05.2, F05.6, F05.7, F05.8 |
| D12 | Tạm ngưng phác đồ cũng áp dụng cho các mục được đối chiếu với nó như một phiên bản sau và các khoảng ngày sinh con mà nó sinh ra; "đến hạn trước" đúng theo bất kỳ phiên bản nào đã đối chiếu; hai ⚪ có cùng các lý do chặn là thống nhất | SAD §17 mục 17; #53 | F03.6, F05.5, F11.8 |
| D13 | Khai báo của bệnh mà phiên bản không có, và "Đã có miễn dịch" đã lưu trên bệnh về sau có quy tắc nhắc lại, bị bỏ qua; ngày bật cờ sau hôm nay được hiểu là hôm nay (đã thay ở v1.7, Phụ lục H) | SAD §17 mục 18; #62 | F05.7, F05.12, F11.5 |
| D14 | Kiểm tra bộ quy tắc: quy tắc nhắc lại nằm ngoài thời gian hiệu lực của phác đồ bị từ chối; phác đồ và quy tắc của bệnh chỉ thông tin bị từ chối, "được cân nhắc trong thai kỳ" được phép với bệnh chỉ thông tin; cảnh báo cho quy tắc có ngày kết thúc, ngày mũi 1 vượt nhóm tuổi và quy tắc trước mang thai không có sản phẩm vaccine sống (hai cảnh báo đầu là tạm thời ở v1.3, là gợi ý khi soạn quy tắc từ v1.4, Phụ lục E); thông điệp cho admin | #63; Q135 (a), Q137, Q139 (a), Q141 | F05.2, F11.4 |

Ghi chú:
- Các mặc định của D9 và điều kiện người lớn cho lịch sử không rõ của D10 thu hẹp câu chữ của v1.2; chủ dự án xác nhận hoặc bác từng điểm khi duyệt issue #66, và điểm nào bị bác sẽ thành một issue bộ máy gợi ý riêng.
- Các khoảng trống đã biết ở v1.3, cả hai đã được đóng ở v1.4 (Phụ lục E): khi chưa tiêm mũi nào, ngày mũi 1 hiển thị có thể rơi vào một nhóm tuổi bắt đầu khác có tuổi tối đa chặt hơn (Q121, #46), và quy tắc nhắc lại, mũi bổ sung hoặc cùng sản phẩm chỉ được xét theo phiên bản hôm nay (#61). Các cảnh báo bộ quy tắc của D14 đã canh giữ cả hai và được giữ lại làm gợi ý khi soạn quy tắc.
- Câu chữ tiếng Việt cuối cùng của `INFO_ONLY` và `DECLARED_UNKNOWN` để lại cho phần việc hiển thị lý do.
- Mọi thay đổi v1.3 phía trên phụ lục này đều được viết trong một dòng có sẵn, nên các dòng của bản tiếng Anh giữ nguyên số dòng của v1.2 tới dòng 596 (mã và kiểm thử của bộ máy gợi ý trích F13.2 và các dòng khác theo số dòng), và bản tiếng Việt giữ cùng cấu trúc dòng.

---

## Phụ lục E — Thay đổi v1.4 (2026-12-10, các bản sửa bộ máy gợi ý #46 và #61)

Các hành vi mà các bản sửa bộ máy gợi ý #46 (PR #78) và #61 (PR #79) thêm so với v1.3: SAD §17 mục 19, và SAD §5.3 bước 7 "Brackets above" cho #46.

| # | Thay đổi (tóm tắt) | Nguồn | Mục đặc tả thay đổi |
|---|---|---|---|
| E1 | Khi mũi kế tiếp là mũi 1, mũi tiêm vào hoặc sau cận trên của nhóm tuổi bắt đầu đã chọn được xét theo một nhóm phía trên, nên ngày cuối cùng được phép của mũi 1 cũng nằm trong tuổi tối đa của các nhóm phía trên còn có thể xét nó; ngày mũi 1 mà nhóm đó từ chối không bao giờ được hiển thị, thay vào đó các ngày bị giới hạn | SAD §5.2 `startAge`, §5.3 bước 7 "Brackets above"; #46; Q146, Q148 | F05.4b |
| E2 | Mũi nhắc lại định kỳ được đối chiếu với mỗi phiên bản sau của quy tắc của bệnh bắt đầu vào hoặc trước ngày quá hạn của nó: số thứ tự mũi hoặc ngày khác nhau cho ⚪ `RULE_CHANGE_PENDING`; mũi nhắc lại hiện là đến hạn sau lịch sử không rõ cần mọi phiên bản như vậy coi nó là đến hạn với cùng số thứ tự mũi và cùng ngày quá hạn, nếu không mục vẫn là ⚪ do lịch sử | SAD §17 mục 19, §5.3 bước 7 và 8; #61; Q155, Q156 | F05.1, F05.12 |
| E3 | Quy tắc mũi bổ sung được phép và quy tắc cùng sản phẩm áp dụng cho một mũi khi có hiệu lực vào ngày tiêm của mũi đó hoặc hôm nay: quy tắc đã hết hiệu lực vẫn tách ra các mũi đã tiêm trong thời gian nó có hiệu lực; mũi có khoảng ngày tiêm chỉ nằm một phần trong thời gian hiệu lực của một quy tắc không có hiệu lực hôm nay là mũi có thể bổ sung; phiên bản sau mà quy tắc mũi bổ sung của nó chia các mũi khác đi cho ⚪ `RULE_CHANGE_PENDING` | SAD §17 mục 19, §5.3 bước 2, 5 và 7; #61; Q152 | F05.1, F05.2 |
| E4 | Các cảnh báo bộ quy tắc `RULE_VALIDITY_BOUNDED` và `DUE_PAST_BRACKET_MAX` được giữ, cùng thông điệp cho admin (F11.4), làm gợi ý khi soạn quy tắc thay vì biện pháp tạm thời; D14 và ghi chú về các khoảng trống đã biết của Phụ lục D trỏ tới đây | SAD §5.2 bảng kiểm tra, §17 mục 19; #63; Q147, Q154 | F05.2, Phụ lục D |

Ghi chú:
- `afterSeries` của quy tắc nhắc lại chỉ một phác đồ và không đi theo các phác đồ thay thế của nó (Q153); kiểm tra bộ quy tắc `AFTER_SERIES_NOT_IN_EFFECT` (F05.2) đã buộc quy tắc nhắc lại kết thúc cùng phác đồ của nó, nên không đổi câu chữ đặc tả nào cho điểm này.
- Không chuỗi giao diện hay thông điệp admin tiếng Việt nào thay đổi: các trường hợp ⚪ mới dùng lại "khuyến cáo sắp thay đổi — hỏi bác sĩ" và "Bổ sung ngày tiêm, tên vaccine của mũi này hoặc ngày sinh để tính lịch", và các thông điệp ở F11.4 giữ nguyên.
- Mọi thay đổi v1.4 phía trên phụ lục này đều được viết trong một dòng có sẵn, nên bản tiếng Anh giữ nguyên số dòng của v1.3 tới dòng 845 và bản tiếng Việt tới dòng 847 (mã và kiểm thử của bộ máy gợi ý trích các dòng theo số dòng).

## Phụ lục F — Thay đổi v1.5 (2026-12-17, các bản sửa bộ máy gợi ý và xác nhận hồ sơ người lớn)

Phụ lục này ghi lại các bản sửa bộ máy gợi ý kể từ v1.4 và các quy tắc về tỉnh / thành và xác nhận hồ sơ người lớn.

| # | Thay đổi (tóm tắt) | Nguồn | Mục đặc tả thay đổi |
|---|---|---|---|
| F1 | Khi tạo và sửa hồ sơ, không hỏi tỉnh / thành và vẫn hiện thông báo về khả năng triển khai tại địa phương cho vaccine TCMR đang triển khai dần | Phụ lục A của đặc tả; #115 | F03.1 |
| F2 | Xác nhận hồ sơ người lớn xét hôm nay đủ 18 tuổi tính từ ngày sinh sớm nhất có thể, hoặc chưa nhập ngày sinh, khi tạo hồ sơ và khi đổi ngày sinh nếu chưa có bản đồng ý. Nút nhanh vẫn xét hôm nay đủ 18 tuổi tính từ ngày sinh muộn nhất có thể | #106, #115 | F03.5, F03.6 |
| F3 | Tự động thoát "Chưa nhập xong" xét cả hai cách xử lý mũi có thể là mũi bổ sung. Tạm ngưng cũng áp dụng cho phác đồ sinh ra kết quả giống nhau khi tách mũi | #81, PR #88 | F03.6, F11.8 |
| F4 | Tạm ngưng xét các quy tắc và phác đồ dùng khi đối chiếu mũi nhắc lại với phiên bản sau, kể cả sau lịch sử không rõ, và phác đồ ban hành lại nguyên vẹn trong khoảng ngày hiển thị. Phác đồ giai đoạn thơ ấu ở phiên bản sau có thể làm một mốc được tính là mốc thơ ấu | #82, PR #89 | F04.5, F11.8 |
| F5 | Khi xét quá tuổi mà chưa có mũi, bỏ qua mũi chắc chắn là mũi bổ sung và kiểm tra nhóm tuổi bắt đầu phía trên còn nhận được mũi 1 hay không. Khi nhóm đó khiến kết luận chưa chắc chắn, vẫn hiện gợi ý nhập ngày sinh đầy đủ dù đã có đủ ngày sinh. So sánh khoảng ngày sinh xét hạn chót ở các ngày sinh sớm hơn | #84, PR #91 | F05.4a, F05.4b, F05.5 |
| F6 | Từ chối quy tắc mũi bổ sung có thể tách mũi dùng sản phẩm mà phác đồ vẫn đề xuất ở độ tuổi đó | #85, PR #92 | F05.2, F11.4 |
| F7 | Từ chối tuổi tối thiểu của mũi 1 muộn hơn độ tuổi mà nhóm tuổi bắt đầu có thể nhận mũi đó | #95, PR #98 | F05.2, F11.4 |
| F8 | Khi chưa tiêm mũi nào, so sánh khoảng ngày sinh theo giới hạn tuổi của quy tắc hiệu lực vào ngày hiển thị và kiểm tra xem ngày sinh sớm hơn có làm một sản phẩm hiển thị mất nhóm tuổi bắt đầu hay không | #96, PR #99 | F05.5 |
| F9 | Tạm ngưng xét quy tắc mũi bổ sung đã tách mũi hoặc làm một mũi có thể là mũi bổ sung khi đối chiếu với phiên bản sau | #97, PR #100 | F11.8 |

F11.4 thêm hai thông điệp admin tiếng Việt cho các lỗi kiểm tra mới. Các trường hợp khác dùng lại chuỗi và bản diễn nghĩa tiếng Anh đã có.

## Phụ lục G — Các thay đổi trong v1.6

| Thay đổi | Căn cứ | Mục |
|---|---|---|
| Lưu một khai báo cho mỗi cặp hồ sơ và bệnh. Giữ thời điểm tạo khi loại khai báo giữ nguyên. Ngày của "Hoãn đến [ngày]" phải sau hôm nay | #120 | F04.6, §5 |
| Kiểm tra ngày dự sinh khi lưu và ghi ngày bật cờ ở máy chủ. Xoá cờ sẽ xoá các ghi chú suy ra từ cờ | #120 | F05.7, §5 |
| Bổ sung ngày hỏi lại và ngày xác nhận lại cùng tính năng nhắc lịch | #120 | §5 |

## Phụ lục H — Các thay đổi trong v1.7

| Thay đổi | Căn cứ | Mục |
|---|---|---|
| Khoảng nhìn lại của `LIVE_VACCINE_BEFORE_PREGNANCY` tính từ ngày sớm nhất trong ba ngày: ngày bật cờ, ngày dự sinh trừ 10 tháng và hôm nay. Bật cờ muộn không còn làm sót vaccine sống đã tiêm quanh thời điểm bắt đầu thai kỳ | #117 | F05.2, F05.7 |

## Phụ lục I — Các thay đổi trong v1.8

| Thay đổi | Căn cứ | Mục |
|---|---|---|
| "Tải dữ liệu của tôi" cho một tệp gồm mọi hồ sơ và lịch sử tiêm mà VaxBook mở lại được, không chứa email, bản ghi đồng ý, cài đặt nhắc lịch hay xác nhận miễn trừ trách nhiệm. Nút "Tải về trước" cho đúng tệp đó, kể cả khi chỉ xoá một hồ sơ | #131 | F01.7 |

## Phụ lục J — Các thay đổi trong v1.9

| Thay đổi | Căn cứ | Mục |
|---|---|---|
| Trang chủ hiện tên VaxBook, một câu nói VaxBook làm gì và lưu ý thông tin chỉ để tham khảo. Chưa có nút nào | #134 | F02 |
| MVP chỉ có giao diện sáng, màu chính xanh mòng két, phông Be Vietnam Pro do app phục vụ | #134 | §3.1 |
| Trình duyệt tối thiểu: Safari và iOS 16.4, Chrome và Edge 111, Firefox 128. Trình duyệt cũ hơn thấy thông báo thay vì trang trắng. Trang mở khi không có JavaScript báo rằng cần bật. Địa chỉ không tồn tại có trang báo không tìm thấy | #134 | §3.1 |

## Phụ lục K — Các thay đổi trong v1.10

| Thay đổi | Căn cứ | Mục |
|---|---|---|
| Thông báo lưu trữ cho khách luôn hiện ở bước 1 và ở danh sách hồ sơ, không có nút đóng. Nút xoá toàn bộ nằm ở danh sách đó cho đến khi có trang cài đặt. Chữ cho hộp xác nhận của nút này và cho lỗi lưu trữ | #144 | F01.2 |
| Chữ cho hộp xoá một hồ sơ khách. Nút "Tải về trước" đến cùng tệp dữ liệu, trước khi đưa web cho khách đến người dùng thật | #144 | F01.4 |
| Trang chủ có nút bắt đầu. Bước 1 phải chọn ít nhất một mục, chọn cả hai thì nhập hồ sơ "Tôi" rồi đến người thân, và câu trả lời không được lưu. Có thể nhập hồ sơ và lịch sử tiêm trước khi tick miễn trừ | #144 | F02 |
| Từ chối ngày sinh nằm hẳn sau hôm nay hoặc ngoài khoảng 1900 đến 2199. Chữ báo lỗi của biểu mẫu hồ sơ | #144 | F03.1 |
| Trên thiết bị cũng chỉ có tối đa một hồ sơ "Tôi" | #144 | F03.2 |
| Khi chưa có trang gợi ý, app đưa người dùng tới danh sách hồ sơ | #144 | F03.4 |
| Khách không bị hỏi xác nhận hồ sơ người lớn; câu hỏi được đặt ra khi chuyển vào tài khoản | #144 | F03.5 |
| Biểu mẫu sửa hồ sơ chỉ có thêm "Tôi đã nhập xong" khi đó là tình trạng đang lưu | #144 | F03.6 |

## Phụ lục L — Các thay đổi trong v1.11

| Thay đổi | Căn cứ | Mục |
|---|---|---|
| Biểu mẫu hồ sơ và biểu mẫu mũi tiêm báo lỗi lưu trữ giống nhau. Hộp xoá mũi tiêm hoạt động như các hộp xoá khác, và không có "Tải về trước" | #145 | F01.2, F01.4 |
| Danh sách hồ sơ cho biết số mũi của từng hồ sơ và dẫn tới lịch sử tiêm | #145 | F03.4 |
| Với khách, "Tôi đã nhập xong" là một nút trên trang lịch sử, chỉ hiện khi "Chưa nhập xong". Việc tự động thoát có cùng trang gợi ý | #145 | F03.6 |
| Trang lịch sử và biểu mẫu mũi tiêm: các trường, thứ tự danh sách, cách hiện ngày. Vaccine là tên gõ tự do cho đến khi chọn được trong danh mục, số mũi chỉ hiện khi user đã nhập, nơi tiêm là văn bản tự do có gợi ý nên không còn lựa chọn "khác" | #145 | F04.1 |
| Tên bệnh lấy từ bộ quy tắc: hiện gì trong lúc tải, khi không tải được, và với bệnh bộ quy tắc không còn | #145 | F04.1 |
| Chữ cho bốn độ chính xác của ngày tiêm. Mức 5 có cùng các khai báo | #145 | F04.2 |
| Chữ báo lỗi của biểu mẫu mũi tiêm, hộp xoá và các thông báo trạng thái. Đổi ngày sinh có thể làm một mũi đã lưu nằm trước ngày sinh. Cảnh báo khi lưu có cùng trang gợi ý | #145 | F04.4 |

## Phụ lục M — Các thay đổi trong v1.12

| Thay đổi | Căn cứ | Mục |
|---|---|---|
| Biểu mẫu mang thai và biểu mẫu hồ sơ báo lỗi lưu trữ giống nhau | #148 | F01.2 |
| Các cờ mang thai được đặt trên một trang riêng, không nằm trên biểu mẫu hồ sơ. Link tới trang đó ẩn với hồ sơ Nam và với trẻ chắc chắn dưới 10 tuổi, và luôn hiện khi đã có tình trạng được lưu | #148 | F03.1, F05.6 |
| Trang "Mang thai": các lựa chọn, ngày dự sinh, chữ báo lỗi, những gì việc lưu vẫn giữ và app đi đâu sau khi lưu | #148 | F05.7 |
| Với khách, thiết bị kiểm tra ngày dự sinh và ghi ngày bật cờ theo cùng quy tắc như máy chủ | #148 | F05.7 |
| Bấm đúp "Lưu" không mở hộp xoá ở trang tiếp theo | #148 | F01.4 |

## Phụ lục N — Các thay đổi trong v1.13

| Thay đổi | Căn cứ | Mục |
|---|---|---|
| Một bảng câu chữ của một gợi ý: các nhóm và tiêu đề, các dòng ngày, sản phẩm và nhãn, câu chữ và nơi hiện của từng mã lý do. Trong đó có các câu mới mang nội dung y khoa, sẽ được rà soát trước khi ra mắt | #149 | F05.13 (mới), §9 |
| Lý do về một mũi gọi tên mũi đó. Câu chữ mới cho mũi có thể không hợp lệ, phần giải thích phác đồ an toàn nhất, các mũi chưa rõ áp dụng lịch nào và tên vaccine chưa đối chiếu được với danh mục. Mức 5 có câu của nó | #149 | F04.2, F05.1, F05.2, F05.3, F05.10, F11.3 |
| Khi chưa có nút nhanh, mục ⚪ của người lớn ghi "Chưa nhập — kiểm tra sổ tiêm". User được báo khi các mũi trước được tính mà không có bản ghi. Nhãn ước lượng theo `estimated` của bộ máy | #149 | F03.6, F04.1, F04.2 |
| Phác đồ đã đủ có mũi nhắc lại còn xa ghi "Mũi nhắc lại dự kiến MM/YYYY". Mũi nhắc lại dựa trên giả định đã đủ mũi cơ bản nói rõ điều đó, và mũi không biết ngày thì không hiện ngày đến hạn | #149 | F05.4, F05.12 |
| Phương án thay thế không nêu số tháng. "Hiện đã có thể tiêm" thay cho tháng sớm nhất, và không bao giờ khi đang mang thai. Khối có ghi chú vaccine sống được mở sẵn. "Chỉ lưu trữ" liệt kê cả bệnh chưa có mũi. Hạn chót có năm, và phác đồ có thể không kịp đủ có câu riêng | #149 | F05.4a, F05.4b |
| Khi ngày sinh không đầy đủ, lời nhẹ hơn, và gợi ý nhập ngày sinh nêu giới hạn tuổi | #149 | F05.5 |
| Câu đầy đủ về vaccine sống thay cho "hỏi bác sĩ". Khi đang mang thai, ghi chú sau sinh thay mọi ngày của mục, và mục không liệt kê vaccine hỏi xem có dùng được không | #149 | F05.7 |
| Mục đang tạm ngưng chỉ hiện việc tạm ngưng và ghi chú vaccine sống | #149 | F05.11 |

## Phụ lục O — Các thay đổi trong v1.14

| Thay đổi | Căn cứ | Mục |
|---|---|---|
| Câu chữ khi một thẻ chạy bản cũ chặn dữ liệu. "Xoá toàn bộ" cũng xoá việc đã tick miễn trừ. Trang gợi ý là trang duy nhất thay đổi vì một thẻ khác | #150 | F01.2 |
| Miễn trừ của khách hiện thay cho gợi ý: câu chữ, và một lần tick cho mỗi thiết bị | #150 | F02 |
| Danh sách hồ sơ và trang lịch sử tiêm có link tới trang gợi ý. App đưa tới danh sách cho đến khi có trang tổng quan gia đình | #150 | F03.4, F04.1 |
| Trang gợi ý cho biết khi hồ sơ đang "Chưa nhập xong". Nút vẫn là cách thoát duy nhất cho đến khi có việc tự động thoát | #150 | F03.6 |
| Trang cho biết khi bệnh của một mũi tiêm không còn trong danh mục. Lưu mũi tiêm chưa có cảnh báo cho đến khi có các cảnh báo lúc lưu | #150 | F04.1, F04.4 |
| Khi bộ quy tắc chưa có nguồn, dòng miễn trừ chuẩn không có "Nguồn: …", và không hiện ngày cập nhật hay nhãn TCMR. Không phát hành bộ quy tắc thật trước khi có đủ cả ba | #150 | F05.4a, F10.1 |
| Khi không có ngày sinh, chưa có bảng theo độ tuổi cho đến khi có F06; chưa có ghi chú "áp dụng cho nữ" cho đến khi bộ quy tắc cho biết bệnh nào phụ thuộc giới tính | #150 | F05.5, F05.6 |
| Bốn dòng về mang thai và ai thấy chúng. "Lưu" và "Huỷ" trên trang mang thai dẫn tới trang gợi ý | #150 | F05.6, F05.7 |
| Gợi ý được tính lại khi sang ngày mới và khi trang được hiện lại, và trang cho biết khi bộ quy tắc là của ngày trước | #150 | F05.9 |
| Trang gợi ý: địa chỉ, thứ tự, các dòng và các lỗi. Câu chữ của trang được đưa đi rà soát trước khi ra mắt | #150 | F05.14 (mới), §9 |

## Phụ lục P — Các thay đổi trong v1.15

| Thay đổi | Căn cứ | Mục |
|---|---|---|
| Khách ghi, đổi và xoá khai báo của một bệnh trên một trang riêng, với câu chữ của trang. Không cần tick miễn trừ | #155 | F01.2, F02.2, F03.6, F04.2, F04.6 |
| Dòng về "Chưa nhập xong" trên trang gợi ý không còn nói mũi còn thiếu chỉ hiện là "Chưa nhập": khi đã ghi "Chưa tiêm mũi nào", mũi đó có thể hiện là quá hạn | #155 | F03.6 |
| Bệnh có những lựa chọn nào: bệnh chỉ thông tin không có, có quy tắc nhắc lại thì không có "Đã có miễn dịch", đã có mũi tiêm thì không có khai báo về lịch sử. Ghi nhận đã lưu luôn hiện và xoá được | #155 | F04.6 |
| Mỗi bệnh một ghi nhận, ngày của ghi nhận, ngày hoãn đến, và khai báo về lịch sử mới bị từ chối khi thẻ khác đã thêm mũi tiêm | #155 | F04.6 |
| Cho đến khi có F08.1, không ai được nhắc hay được hỏi lại, và biểu mẫu nói rõ | #155 | F04.6 |
| Khai báo "chưa rõ" có thể che cả các mũi sau của một bệnh chưa có mũi nào | #155 | F04.2 |
| Mục gợi ý nói gì về ghi nhận đã lưu. Trong "Đã ghi nhận", mục cho biết khi có thể đã quá tuổi hoặc bệnh có giới hạn tuổi, và về thai kỳ, đang có hoặc dự định. Câu của mức 5 có dạng riêng khi mang thai | #155 | F05.4a, F05.13 |
| Mỗi mục có link tới trang, kể cả mục đang tạm ngưng, và ghi nhận của bệnh không còn trong danh mục được liệt kê. Câu chữ mới được đưa đi rà soát trước khi ra mắt | #155 | F05.11, F05.14, §9 |

## Phụ lục Q — Các thay đổi trong v1.16

| Thay đổi | Căn cứ | Mục |
|---|---|---|
| Người lớn trả lời "Bạn đã từng tiêm chưa?" cho một bệnh bằng một lần chạm trên trang gợi ý. Mục nào hỏi, câu hỏi dành cho ai, và tên các nút. Câu về giai đoạn chưa có nút đã được bỏ | #156 | F03.6, F05.13, F05.14 |
| Mỗi nút lưu gì và hoàn lại thế nào. Không hỏi xác nhận, không có trạng thái đang bấm, mỗi lần một bệnh. Ghi nhận hoãn đã hết hạn thì sao | #156 | F03.6, F04.2, F04.6 |
| Chỉ lưu câu trả lời khi câu hỏi còn đứng, trả lời lại đúng câu đó là thành công, và cách báo khi lỗi | #156 | F03.6 |
| Sau khi trả lời: focus, khối được mở, dòng trạng thái, và không nhận câu trả lời hay lần chạm thứ hai khi các mục đang đổi chỗ. Câu chữ mới được đưa đi rà soát trước khi ra mắt | #156 | F05.14, §9 |

## Phụ lục R — Các thay đổi trong v1.17

| Thay đổi | Căn cứ | Mục |
|---|---|---|
| Sau khi lưu một mũi, dòng trạng thái cảnh báo khi khoảng cách, độ tuổi hoặc số thứ tự của mũi có vẻ sai, bằng các dòng của trang gợi ý. Mũi được lưu trước. Câu về giai đoạn chưa có cảnh báo đã được bỏ | #157 | F04.4 |
| Lưu một mũi tiêm, hoặc một khai báo về lịch sử, có thể đưa hồ sơ ra khỏi "Chưa nhập xong". Bốn điều kiện quyết định, không còn riêng danh sách bệnh chờ nhập của bộ máy, và khai báo ghi nhận không còn được tính vào việc này. Nút vẫn còn, và không còn là lối ra duy nhất. Sau một câu trả lời bằng nút nhanh, trang khi đó lên đầu, nơi có thông báo. Câu chữ mới vào lần kiểm tra trước khi ra mắt | #157 | F03.6, F04.6, F05.14, §9 |
| Không cảnh báo và không thoát trước khi tick miễn trừ hoặc khi chưa có bộ máy tải cho ngày hôm nay. Biểu mẫu mũi tiêm và trang của một bệnh khởi động bộ máy sau khi đã tick | #157 | F02.2, F03.6, F04.4, F05.14 |
| Trang lịch sử tiêm có link "Sửa hồ sơ". Lần gửi thứ hai trong lúc đang lưu bị bỏ qua, và trang không nhận lần chạm nào trong nửa giây sau "Tôi đã nhập xong" | #157 | F03.6, F04.1, F04.4 |

## Phụ lục S — Các thay đổi trong v1.18

| Thay đổi | Căn cứ | Mục |
|---|---|---|
| Ghi chú về vaccine sống có thể tính cả mũi ghi sản phẩm không liệt kê bệnh đó hoặc không có trong phiên bản danh mục đang dùng. Bản ghi có lỗi về ngày tiêm vẫn không được tính. Ghi chú chỉ bổ sung lý do | #162 | F05.7 |

## Phụ lục T — Các thay đổi trong v1.19

| Thay đổi | Căn cứ | Mục |
|---|---|---|
| Khách có thể chọn vaccine trong danh mục, gõ tên hoặc để không rõ. Vaccine được chọn sẽ đánh dấu các bệnh tương ứng và người dùng có thể đổi các dấu chọn. Câu chữ mới được đưa vào đợt rà soát trước khi ra mắt | #163 | F04.1, §9 |
| Có thể giữ sản phẩm đã ngừng hoặc mã không còn trong bộ quy tắc trên chính mũi đã lưu. Lịch sử hiện nhãn tương ứng và gợi ý dùng tên vaccine đã biết để phân biệt các mũi cùng ngày | #163 | F04.1, F05.13, F11.3 |
| Các lý do cảnh báo giữ nguyên. Đổi tên vaccine có thể làm đổi dòng cảnh báo | #163 | F04.4 |

## Phụ lục U — Các thay đổi trong v1.20

| Thay đổi | Căn cứ | Mục |
|---|---|---|
| Thông báo luôn hiện khi bệnh chỉ thông tin được đánh dấu. Ô chọn liên kết với thông báo để trình đọc màn hình đọc được, và khi đánh dấu bằng tay hoặc chọn vaccine, các thông báo mới được đọc cùng nhau | #164 | F04.1, ACCESSIBILITY.md |
| Sau mỗi lần lưu mũi tiêm, kể cả khi chỉ sửa ghi chú, lời xác nhận kèm thông báo cho các bệnh chỉ thông tin mà bộ quy tắc xác định được, trước cảnh báo hoặc thông báo tự động thoát | #164 | F04.4 |

## Phụ lục V — Các thay đổi trong v1.21

| Thay đổi | Căn cứ | Mục |
|---|---|---|
| Khách có thể tải tệp dữ liệu ở danh sách hồ sơ và trong hộp thoại xoá một hồ sơ hoặc xoá toàn bộ. Web cho khách cần mở lại được tệp trước khi đến người dùng thật | #171 | F01.2, F01.4 |
| App thông báo kết quả khi tải tệp và giữ nguyên trang đang mở cùng dữ liệu của khách | #171 | F01.7, SAD §6.3, ACCESSIBILITY.md |

## Phụ lục W — Các thay đổi trong v1.22

| Thay đổi | Căn cứ | Mục |
|---|---|---|
| Khách có thể mở tệp dữ liệu từ bước 1 hoặc danh sách hồ sơ. Thiết bị giữ nguyên hồ sơ đã có và báo những hồ sơ được thêm hoặc giữ lại | #172 | F01.4, F01.7, F02 |
| Khi mở tệp, thiết bị giữ tối đa một hồ sơ "Tôi" và hỏi hồ sơ đó là của ai khi cần | #172 | F03.2, SAD §6.3, ACCESSIBILITY.md |
