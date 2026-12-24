import { Link } from "react-router";
import { BrandMark } from "../brand-mark";
import { primaryButton } from "../button";
import { usePageHeading } from "../use-page-heading";
import { FamilyArt } from "./family-art";

export function HomePage() {
  const heading = usePageHeading("VaxBook");
  return (
    <main className="grid min-h-dvh grid-rows-[auto_1fr] lg:grid-cols-2 lg:grid-rows-1">
      <div className="flex items-center justify-center bg-secondary px-6 py-10 lg:order-last lg:p-16">
        <FamilyArt className="w-full max-w-72 lg:max-w-lg" />
      </div>
      <div className="mx-auto w-full max-w-xl px-6 py-10 lg:self-center lg:px-12">
        <h1
          ref={heading}
          tabIndex={-1}
          className="flex flex-wrap items-center gap-x-4 gap-y-2 text-[min(2.25rem,15vw)] leading-tight font-bold tracking-tight text-primary outline-none lg:text-6xl"
        >
          <BrandMark className="size-12 lg:size-16" />
          VaxBook
        </h1>
        <p className="mt-6 text-[1.375rem] text-balance lg:mt-8 lg:text-2xl lg:leading-relaxed">
          Lưu lịch sử tiêm chủng của bạn và người thân, và xem nên cân nhắc tiêm gì tiếp theo.
        </p>
        <Link to="/bat-dau" className={`${primaryButton} mt-8 w-full sm:w-auto`}>
          Bắt đầu
        </Link>
        <p className="mt-8 border-t border-border pt-6 text-balance text-muted-foreground">
          Thông tin chỉ để tham khảo, không thay thế tư vấn của bác sĩ.
        </p>
      </div>
    </main>
  );
}
