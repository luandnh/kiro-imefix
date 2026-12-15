# kiro-imefix

<p align="center">
  <img src="assets/logo.svg" alt="kiro-imefix logo" width="112">
</p>

<p align="center">
  <a href="https://github.com/luandnh/kiro-imefix/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/luandnh/kiro-imefix/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/luandnh/kiro-imefix/releases/latest"><img alt="Bản phát hành mới nhất" src="https://img.shields.io/github/v/release/luandnh/kiro-imefix"></a>
  <a href="LICENSE"><img alt="Giấy phép" src="https://img.shields.io/github/license/luandnh/kiro-imefix"></a>
</p>

<p align="center"><a href="README.md">Read in English</a></p>

`kiro-imefix` chạy [kiro-cli](https://kiro.dev) phía sau một pseudo-terminal và gửi từng phím vào chương trình một, thay vì gửi nguyên một cụm. Nó ra đời vì bộ gõ tiếng Việt và kiro-cli không đồng ý với nhau về cách sửa một từ.

Gõ tiếng Việt trong kiro-cli v3 thì `chào` thành `cào`. Bàn phím và OpenKey đều không sai. Chỉ là bộ gõ và chương trình hiểu khác nhau về một chuỗi byte ngắn, và kiro-imefix đứng giữa để hòa giải.

## Chuyện gì đang xảy ra

OpenKey và các bộ gõ tương tự sửa chữ bằng cách ghi đè. Khi bạn gõ `chao`, các chữ cái thô đã tới chương trình rồi. Sau đó bộ gõ gửi một cụm gồm ký tự giữ chỗ U+202F, vài phím xóa lùi để xóa từ cũ, rồi chữ đã bỏ dấu (`ào`).

Một chương trình có bộ xử lý dòng đầy đủ sẽ chèn ký tự giữ chỗ rồi xóa nó đi, nên cụm đó gần như vô hình. kiro-cli v3 không chèn U+202F nhưng vẫn thực hiện từng phím xóa lùi. Kết quả là mất một ký tự thật, và `chào` trở thành `cào`.

Có hai thứ gây ra lỗi: chương trình đọc cả cụm như một lần, và ký tự giữ chỗ bị bỏ qua trong khi các phím xóa lùi thì không. kiro-imefix xử lý cả hai. Nó bỏ U+202F cùng đúng một phím xóa lùi đi kèm, rồi ghi từng phím còn lại riêng lẻ để chương trình xử lý theo thứ tự.

## Cài đặt

Mỗi [bản phát hành](https://github.com/luandnh/kiro-imefix/releases) có sẵn file nén cho từng hệ điều hành và kiến trúc. Tải file phù hợp, giải nén, rồi đặt binary vào thư mục có trong `PATH`:

```sh
tar -xzf kiro-imefix_1.0.0_darwin_arm64.tar.gz
install -m 755 kiro-imefix ~/.local/bin/kiro-imefix
```

File `checksums.txt` trong cùng bản phát hành chứa mã SHA-256 của từng file nén.

Nếu bạn đã có Go 1.27.4 trở lên, có thể bỏ qua bước tải file:

```sh
go install github.com/luandnh/kiro-imefix/cmd/kiro-imefix@latest
```

Hoặc build từ mã nguồn:

```sh
git clone https://github.com/luandnh/kiro-imefix
cd kiro-imefix
make install
```

`make install` đặt binary vào `~/.local/bin`. Đặt `PREFIX=/usr/local` nếu muốn đổi chỗ.

Hiện hỗ trợ Linux và macOS trên amd64 và arm64. Windows chưa chạy được: phần pty dùng `SIGWINCH` và termios, `cmd/kiro-imefix` không biên dịch trên đó. Nếu bạn cần, gửi pull request nhé.

## Cách dùng

`kiro-imefix` cư xử giống chương trình nó bọc. Mọi tham số được chuyển nguyên vẹn, nên lệnh quen thuộc vẫn hoạt động:

```sh
kiro-imefix                  # kiro-cli
kiro-imefix chat             # kiro-cli chat
kiro-imefix --help           # trợ giúp của kiro-cli
```

Cách tiện nhất là thêm alias:

```sh
alias kiro-cli=kiro-imefix
```

Alias chỉ có tác dụng trong shell tương tác. Với script hay tiến trình con, dùng một wrapper script đặt trong thư mục xuất hiện trước trên `PATH`. kiro-imefix tìm `kiro-cli` thật trên `PATH` và bỏ qua file nào cùng binary với chính nó, nên một symlink tên `kiro-cli` trỏ về kiro-imefix sẽ không tạo vòng lặp: bạn sẽ nhận lỗi `not found in PATH`.

Khi stdin hoặc stdout không phải terminal, không có gì phải điều tiết. kiro-imefix thay thế tiến trình của chính nó bằng chương trình được bọc, nên pipe, editor hook và script nhìn thấy chương trình trực tiếp, không thêm tiến trình trung gian.

Muốn trỏ kiro-imefix sang chương trình khác thì đặt `KIRO_IMEFIX_COMMAND`:

```sh
KIRO_IMEFIX_COMMAND=vim kiro-imefix notes.txt
```

### Phân biệt kiro-imefix và chương trình được bọc

kiro-imefix không tự phân tích tham số dòng lệnh, vì làm vậy sẽ đụng với flag của kiro-cli. Có hai tham số dành riêng cho kiro-imefix và chỉ có tác dụng khi nó là tham số duy nhất:

```sh
kiro-imefix --kiro-imefix-help      # trợ giúp của kiro-imefix
kiro-imefix --kiro-imefix-version   # phiên bản kiro-imefix
```

`kiro-imefix --help` (không kèm gì khác) in trợ giúp của kiro-cli. `kiro-imefix --kiro-imefix-help chat` sẽ chuyển cả hai tham số cho kiro-cli.

## Các chế độ

Đường nhập có ba chế độ. `split` là mặc định và gần như chắc chắn là chế độ bạn cần.

| Chế độ | Cách hoạt động | Khi nào dùng |
|--------|----------------|--------------|
| `split` | Chia mỗi lần đọc thành từng phím. Chuỗi escape, ký tự UTF-8 và bracketed paste được giữ nguyên. Mỗi phím được ghi xuống pty riêng, cách nhau ít nhất `KIRO_IMEFIX_DELAY_MS`. | kiro-cli và mọi TUI xử lý sai cụm phím của bộ gõ. Đây là chế độ xử lý lỗi ban đầu. |
| `coalesce` | Bỏ mọi cặp "ký tự in được rồi tới xóa lùi" trong cùng một lần đọc, phần còn lại ghi một lần. Không có độ trễ. | Chương trình bị lỗi với cụm phím nhưng không chịu được độ trễ. Cách này khá thô: một phím xóa lùi thật lọt vào cùng lần đọc với ký tự trước nó cũng bị bỏ theo. |
| `off` | Chuyển dữ liệu vào nguyên vẹn. Chương trình vẫn chạy sau pty và `KIRO_IMEFIX_DEBUG` vẫn ghi lại những gì nhận được. | Kiểm tra xem có phải lỗi do chính kiro-imefix, hoặc chạy chương trình bạn tin là tự xử lý tốt bộ gõ. |

Chế độ `split` giữ cho TUI luôn ở tình huống đơn giản: nó không bao giờ nhận một cụm phím, nên không phải quyết định cách áp dụng nhiều phím xóa lùi liên tiếp.

Gõ một từ dài ở chế độ `split` tốn độ trễ cho từng phím. Với mặc định 2ms, người gõ không cảm nhận được. Dán văn bản thì không bị ảnh hưởng vì bracketed paste được giữ thành một token.

## Cấu hình

kiro-imefix đọc cấu hình từ biến môi trường lúc khởi động. Tham số dòng lệnh không bao giờ được phân tích, nên không thể đụng với chương trình được bọc.

| Biến | Mặc định | Ý nghĩa |
|------|----------|---------|
| `KIRO_IMEFIX_COMMAND` | `kiro-cli` | Chương trình sẽ chạy. Tên không có dấu gạch chéo được tìm trên `PATH`; đường dẫn có dấu gạch chéo được dùng nguyên. |
| `KIRO_IMEFIX_MODE` | `split` | `split`, `coalesce`, hoặc `off`. |
| `KIRO_IMEFIX_DELAY_MS` | `2` | Thời gian chờ tối thiểu giữa các lần ghi ở chế độ `split`, tính bằng mili giây. Chấp nhận số lẻ (`0.5`), `0` là tắt độ trễ. |
| `KIRO_IMEFIX_KEEP_DUMMY` | chưa đặt | `1` hoặc `true` để tắt bộ lọc U+202F, giữ ký tự giữ chỗ của OpenKey lại. Hữu ích khi đoán xem lớp nào làm mất ký tự. |
| `KIRO_IMEFIX_DEBUG` | chưa đặt | Đường dẫn file nhận mỗi lần đọc từ stdin một dòng. Xem bên dưới. |

Giá trị không hợp lệ dừng kiro-imefix trước khi chương trình được bọc kịp chạy, in lỗi ra stderr và trả mã thoát 2. Bao gồm chế độ không tồn tại, độ trễ âm hoặc không phải số, và giá trị không phải boolean cho `KIRO_IMEFIX_KEEP_DUMMY`.

`KIRO_IMEFIX_DEBUG` ghi các byte thô của từng lần đọc, có dấu nháy và mốc thời gian:

```
1750000000.1234 in  "c"
1750000000.1342 in  "h"
1750000000.1401 in  "\xe2\x80\xaf\x7f"
```

File log ghi lại mọi thứ bạn gõ, kể cả mật khẩu bạn gõ trong chương trình được bọc, và file được tạo với quyền 0600. Chỉ dùng khi đang tìm lỗi rồi xóa đi.

## Mã thoát

kiro-imefix trả về mã thoát của chương trình được bọc, và có thêm vài mã cho lỗi xảy ra trước khi chương trình kịp chạy.

| Mã | Ý nghĩa |
|----|---------|
| mã của chương trình | Chương trình được bọc thoát bình thường. |
| `128+N` | Chương trình được bọc bị giết bởi tín hiệu N. |
| `1` | kiro-imefix không chuyển được terminal sang chế độ raw. |
| `2` | Một giá trị cấu hình không phân tích được. |
| `127` | Không tìm thấy chương trình, không khởi động được, hoặc `exec` thất bại ở nhánh không có terminal. |

## Cách hoạt động

```
        stdin            tokenizer           U+202F filter        pacer
terminal ──────▶ raw bytes ──▶ keys ──▶ keys minus placeholder ──▶ one key per write ──▶ pty ──▶ kiro-cli
        ◀───────────────────────────── raw output copied verbatim ◀──────────────────────────── pty
```

Tokenizer hiểu vừa đủ ngữ pháp chuỗi escape để giữ nguyên phím mũi tên, câu trả lời OSC như truy vấn màu terminal, và bracketed paste. Nó cũng giữ lại một chuỗi UTF-8 bị cắt ngang giữa hai lần đọc. Bộ lọc chỉ là máy trạng thái hai bước: nhớ rằng vừa thấy U+202F và chỉ nuốt đúng phím xóa lùi kế tiếp. Pacer chỉ lo mỗi việc giữ độ trễ.

Hai tài liệu đi sâu hơn. [docs/design.md](docs/design.md) nói về cách chia tiến trình, các goroutine, và lý do đằng sau từng quyết định. [docs/spec.md](docs/spec.md) là mô tả chuẩn cho đường xử lý dữ liệu vào và hợp đồng dòng lệnh, viết đủ chặt để một bản cài đặt khác có thể làm giống.

## Khi nào không cần kiro-imefix

Nếu bạn gõ không dùng bộ gõ, hoặc TUI của bạn xử lý OpenKey đúng, thì không có gì phải sửa: chạy trực tiếp chương trình cho xong. Nếu chỉ muốn có log debug, `KIRO_IMEFIX_MODE=off` vẫn giữ pty trong luồng mà dữ liệu vào đi thẳng. Còn nếu chương trình lỗi y hệt khi không có kiro-imefix, lỗi nằm ở chương trình hoặc ở bộ gõ và nên báo lên đó.

## Phát triển

```sh
make test         # go test -race ./...
make lint         # kiểm tra gofmt + golangci-lint
make build        # bin/kiro-imefix với phiên bản lấy từ git describe
make snapshot     # tạo file phát hành cục bộ bằng GoReleaser, không đẩy lên
```

Mã nguồn gồm hai package. `cmd/kiro-imefix` chứa CLI, cấu hình, thiết lập pty, xử lý tín hiệu, và các goroutine vận chuyển byte. `internal/input` chứa tokenizer, bộ lọc U+202F, và phần gộp dùng cho chế độ `coalesce`. Package input không phụ thuộc terminal hay tiến trình, nên test của nó là unit test thường.

Bản phát hành được tạo bằng cách đẩy tag như `v1.0.0`. Workflow release chạy vet và test kèm race detector trên Linux, sau đó GoReleaser build file nén, ghi `checksums.txt`, và xuất bản release với ghi chú lấy từ `CHANGELOG.md`. CI chạy các bước kiểm tra tương tự và cross-compile cho cả hai kiến trúc macOS. [CONTRIBUTING.md](CONTRIBUTING.md) có chi tiết cho người đóng góp.

## Tài liệu

- [docs/design.md](docs/design.md): cách chia tiến trình, goroutine, và lý do các chế độ được thiết kế như hiện tại.
- [docs/spec.md](docs/spec.md): quy tắc đường xử lý dữ liệu vào, hợp đồng cấu hình, mã thoát.
- [docs/troubleshooting.md](docs/troubleshooting.md): vẫn mất ký tự, gõ bị chậm, `kiro-cli not found`, và các triệu chứng khác.
- [CHANGELOG.md](CHANGELOG.md): thay đổi qua từng phiên bản.
- [SECURITY.md](SECURITY.md): cách báo lỗi bảo mật.

## Giấy phép

MIT. Xem [LICENSE](LICENSE).
