import { Link } from "react-router";
import { BrandMark } from "../brand-mark";
import { usePageTitle } from "../use-page-title";

export function NotFoundPage() {
  usePageTitle("Không tìm thấy trang – VaxBook");
  return (
    <main className="mx-auto flex min-h-dvh max-w-xl flex-col items-start justify-center px-6 py-10">
      <BrandMark className="size-14" />
      <h1 className="mt-8 text-3xl leading-snug font-bold text-balance text-primary lg:text-4xl lg:leading-snug">
        Không tìm thấy trang
      </h1>
      <p className="mt-4 text-xl leading-relaxed text-pretty">
        Địa chỉ này không có trên VaxBook. Hãy kiểm tra lại đường dẫn hoặc về trang chủ.
      </p>
      {/* A full load, so focus and the page title start over for screen readers. */}
      <Link
        to="/"
        reloadDocument
        className="mt-8 inline-flex min-h-12 items-center rounded-xl bg-primary px-6 py-3 font-bold text-primary-foreground hover:bg-foreground"
      >
        Về trang chủ
      </Link>
    </main>
  );
}
