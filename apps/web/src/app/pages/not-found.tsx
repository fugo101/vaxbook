import { Link } from "react-router";
import { BrandMark } from "../brand-mark";
import { primaryButton } from "../button";
import { usePageHeading } from "../use-page-heading";

export function NotFoundPage() {
  const heading = usePageHeading("Không tìm thấy trang – VaxBook");
  return (
    <main className="mx-auto flex min-h-dvh max-w-xl flex-col items-start justify-center px-6 py-10">
      <BrandMark className="size-14" />
      <h1
        ref={heading}
        tabIndex={-1}
        className="mt-8 text-3xl leading-snug font-bold text-balance text-primary outline-none lg:text-4xl lg:leading-snug"
      >
        Không tìm thấy trang
      </h1>
      <p className="mt-4 text-xl leading-relaxed text-pretty">
        Địa chỉ này không có trên VaxBook. Hãy kiểm tra lại đường dẫn hoặc về trang chủ.
      </p>
      <Link to="/" className={`${primaryButton} mt-8`}>
        Về trang chủ
      </Link>
    </main>
  );
}
