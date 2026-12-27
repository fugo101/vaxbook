# VaxBook — MVP Feature Specification

| | |
|---|---|
| **Version** | 1.22 |
| **Date** | 2026-12-26 |
| **Status** | Feature stage finalized (2 review rounds, Appendix A). v1.1: adjusted per SAD (see Appendix B). v1.2: engine semantics settled (Appendix C). v1.3: engine clarifications and post-S8 issues #53, #56, #62, #63, #64 (Appendix D). v1.4: engine fixes #46 and #61 (Appendix E). v1.5: engine fixes and profile consent (Appendix F), the adult-age reading of F03.5, and decision numbers frozen (#115). v1.6 adds disease declarations and pregnancy status to the account API (Appendix G, #120). v1.7: turning the pregnant flag on late no longer shortens the live-vaccine look-back (Appendix H, #117). v1.8: what "Tải dữ liệu của tôi" ("Download my data") gives (Appendix I, #131). v1.9: the home page, the light theme and the browser floor (Appendix J, #134). v1.10: guest profiles on the device (Appendix K, #144). v1.11: a guest's vaccination history on the device (Appendix L, #145). v1.12: a guest records a pregnancy, or a planned one (Appendix M, #148). v1.13: the texts of a recommendation (F05.13, Appendix N, #149). v1.14: a guest's disclaimer and recommendations page (F05.14, Appendix O, #150). v1.15: a guest records something about one disease that is not a dose (F04.6, Appendix P, #155). v1.16: an adult answers "Bạn đã từng tiêm chưa?" ("Have you ever been vaccinated?") for a disease with one tap (F03.6, Appendix Q, #156). v1.17: a save warns about a dose whose interval, age or number looks wrong, and can take a profile out of "Chưa nhập xong" ("Not finished entering") by itself (F03.6, F04.4, Appendix R, #157). v1.18: the live-vaccine note covers doses whose product is unknown for the disease (F05.7, Appendix S, #162). v1.19: a guest can choose a catalog vaccine when recording a dose (F04.1, Appendix T, #163). v1.20: the dose form and the save confirmation tell the user when a disease is information-only (F04.1, F04.4, Appendix U, #164). v1.21 adds the guest download and "Tải về trước" ("Download first") in the delete dialogs (F01.2, F01.4, F01.7, Appendix V, #171). v1.22 adds opening a data file as guest data (F01.4, F01.7, F02, F03.2, Appendix W, #172) |
| **Related documents** | [`docs/research/2026-11-10-feature-research.md`](research/2026-11-10-feature-research.md), [`docs/sad.md`](sad.md), [`GLOSSARY.md`](../GLOSSARY.md) |
| **Vietnamese version** | [`feature-spec-mvp.vi.md`](feature-spec-mvp.vi.md) (reference copy; this English file prevails) |

> This document describes only **features** (what to do, business rules, scope). Architecture, technology and infrastructure belong to the SAD.
> Items marked **(UNVERIFIED)** are based on research that has not been confirmed against the original source.

---

## 1. Overview

### 1.1 Goals
VaxBook is a web app that helps users in Vietnam:
1. Store the vaccination history of themselves and their family members.
2. Know **what to consider getting vaccinated with now**, based on age, sex, vaccination history and the age schedule table.
3. Look up the disease catalog, the vaccine lines for each disease, and the age schedule table.

### 1.2 Positioning
- **Nonprofit**, a personal support tool, run by one individual.
- Information is **for reference and recommendation only**. The decision to vaccinate belongs to the user after consulting a doctor.
- We try to build the most accurate data possible, but it **does not replace a doctor** and **is not an authoritative data source**.
- The level of responsibility may be raised in the future if an organization steps in as a sponsor.

### 1.3 Target users
| Persona | Description | Main needs |
|---|---|---|
| **Individual** | Single middle-aged person, uses it only for themselves, often does not remember childhood vaccination history | Know what they should get at their current age, reminders for periodic booster doses |
| **Parents** | Track vaccinations for young children (0–6 years is the most dose-dense period) | Not miss milestones, know which doses are free (TCMR, Vietnam's Expanded Programme on Immunization, free at commune health stations) |
| **Caregiver** | Tracks for elderly parents, may not track for themselves | Recommendations for older adults (flu, pneumococcal, shingles…) |

### 1.4 Differences from existing solutions
Existing solutions (VNeID, the national immunization system, the VNVC app, the Long Châu app, older apps no longer updated) are described in detail in the research document. VaxBook differs in:
1. A **neutral** vaccination record that collects doses from everywhere (TCMR, VNVC, Long Châu, abroad, paper vaccination booklets).
2. Recommendations **with citations**, not tied to selling anything.
3. Handles cases of **not remembering the vaccination date, not remembering the vaccine name, not remembering childhood history**.
4. Covers adults, older adults, and women who are pregnant / planning a pregnancy.

---

## 2. Product principles

| # | Principle | Application |
|---|---|---|
| P1 | **Safe when uncertain** | When data is incomplete, never recommend a dose *earlier* than is safe, and do not recommend a dose that may already be *past the maximum age*; put it in the "Chưa rõ" ("Unclear") bucket instead of guessing |
| P2 | **Always cite sources** | Every recommendation / rule has a citation and the rule set update date |
| P3 | **Reference, not prescription** | Wording "có thể cân nhắc" ("may consider"), always with "hỏi bác sĩ" ("ask a doctor") |
| P4 | **Minimal collection** | Collect only what is needed; every demographic field can be left blank |
| P5 | **Do not discourage the user** | Do not flood the user with red warnings; group unclear items into one bucket |
| P6 | **Design for extension** | Deferred features (prices, push, sharing, profile transfer…) must be addable without a large migration |

---

## 3. Scope

### 3.1 IN the MVP

| ID | Group | Features |
|---|---|---|
| F01 | Access | Email OTP sign-in; guest mode; transfer guest data to an account; deletion; withdraw consent; change email; download my data |
| F02 | Getting started | Choose who to track; accept the disclaimer; consent to data processing |
| F03 | Profiles | Multiple profiles per account; optional "Me" profile; personal / family UI inferred automatically; consent confirmation for other adults' profiles; history status when creating a profile |
| F04 | Vaccination history | Entry by disease, optional product, combination vaccine doses, date precision, "không nhớ thời nhỏ" ("don't remember childhood"), input validation, per-disease records after asking a doctor |
| F05 | Recommendation engine | Recommendations by age, sex, history, dose intervals, catch-up, product series, periodic boosters, pregnancy |
| F06 | Age schedule table | Public version + personalized version; list layout on mobile |
| F07 | Catalog | Diseases, products (no prices), links to VNVC / Long Châu |
| F08 | Notifications | In-app notification center; reminder emails batched per account; channel settings |
| F09 | Printout | Print page for one profile's vaccination history |
| F10 | Data transparency | 4-tier disclaimer; "Về dữ liệu" ("About the data") page; "Báo sai dữ liệu" ("Report a data error") button |
| F11 | Admin | Manage the catalog & rules through changesets; diff, approve, publish, rollback; emergency suspension (suspend scheduling); error report queue |
| F12 | MCP admin | Add / edit / delete data as changesets; dry-run the recommendation engine |
| F13 | AI review | 5 expert roles; block publishing when there are high-severity errors |

Platform: **mobile-first** web, **Vietnamese only**, basic PWA (installable to the home screen). The web app, the admin area and, as far as applicable, the emails target **WCAG 2.2 level AA** ([`ACCESSIBILITY.md`](../ACCESSIBILITY.md)); color is never the only signal, so every bucket keeps its text label in every surface, emails and the print page included.

Look and browsers:
- **Light theme only** in the MVP. The main color is a blue-teal on a white background, away from the red, orange, yellow and green of the recommendation buckets. Text is large and clear, in Be Vietnam Pro, served by the app.
- **Browser floor:** Safari and iOS 16.4, Chrome and Edge 111, Firefox 128. An older browser gets "Trình duyệt này quá cũ. Hãy cập nhật hoặc dùng máy khác." ("This browser is too old. Update it or use another device.") instead of a blank page.
- A page without JavaScript says it needs it: "VaxBook cần JavaScript để chạy. Hãy bật JavaScript trong trình duyệt rồi tải lại trang." ("VaxBook needs JavaScript to run. Turn JavaScript on in your browser, then reload the page.")
- An unknown address shows "Không tìm thấy trang" ("Page not found"), "Địa chỉ này không có trên VaxBook. Hãy kiểm tra lại đường dẫn hoặc về trang chủ." ("This address is not on VaxBook. Check the link or go to the home page.") and the link "Về trang chủ" ("Go to the home page").

### 3.2 NOT in the MVP
Items covered in §6 are pre-designed so they are easy to add; the remaining items (center map, stock availability, vaccination packages, native app) have no pre-design yet.
- Per-source prices & price sync (VNVC, Long Châu, …)
- Web push
- Sharing one profile with multiple accounts for joint management
- **Splitting a profile into its own account / moving a profile to another account**
- Google sign-in
- Vaccination record photos, OCR
- Sync from VNeID / the national immunization system
- Recommendations based on underlying conditions, travel, occupation
- Vaccination appointment booking, center map, stock availability, vaccination packages
- English, native app

---

## 4. Detailed specification

### F01 — Access & accounts

**F01.1 Email OTP sign-in**
- An account is identified only by **email**. Do not collect phone number, real full name, citizen ID card (CCCD), or address.
- Passwordless sign-in with an OTP code sent by email.
- Signing out clears all of the account's profile and history data temporarily stored on the device.

**F01.2 Guest mode**
- Guests can: create temporary profiles, enter history, view recommendations, the age schedule table, and the catalog.
- Guest data is **stored only in the browser**; guests do not receive reminder emails and have no notification center (banner only).
- Show clearly: "Dữ liệu chỉ lưu trên thiết bị này, có thể mất nếu xoá dữ liệu trình duyệt. Trình duyệt có thể tự xoá nếu lâu không mở hoặc khi dùng chế độ ẩn danh; người khác dùng chung thiết bị có thể xem được." ("Data is stored only on this device and may be lost if browser data is cleared. The browser may clear it automatically if it is not opened for a long time or when using incognito mode; other people sharing the device can see it.")
- Guest settings always have a **"Xoá toàn bộ dữ liệu trên thiết bị này"** ("Delete all data on this device") button (with confirmation).
- The notice above is always visible on step 1 (F02) and on the list of profiles (F03.4). It has no close button.
- Until the app has a settings page, the delete-all button is on the list of profiles. When the list has at least one profile, "Tải dữ liệu của tôi" ("Download my data") is under the storage notice and above the delete-all button. The confirmation asks "Xoá toàn bộ dữ liệu trên thiết bị này?" ("Delete all data on this device?") and says "Mọi hồ sơ và lịch sử tiêm trên thiết bị này sẽ bị xoá và không khôi phục được." ("Every profile and vaccination history on this device will be deleted and cannot be restored."). The delete and cancel buttons are "Xoá toàn bộ" ("Delete all") and "Huỷ" ("Cancel"). Afterwards nothing is left on the device, and the home page opens and says "Đã xoá toàn bộ dữ liệu trên thiết bị này." ("All data on this device was deleted.") It removes the disclaimer acceptance (F02.2) too, so the next person ticks again.
- The app says that something was saved or deleted only when it was. When the data on the device cannot be written or read:
  - A failed save keeps what was typed: "Chưa lưu được. Nội dung bạn nhập vẫn còn trên trang này. Hãy thử lại." ("Not saved. What you typed is still on this page. Try again.") A failed deletion says in its dialog "Chưa xoá được. Hãy thử lại." ("Not deleted. Try again.")
  - A failed read shows a page "Không đọc được dữ liệu trên thiết bị này" ("The data on this device cannot be read") with the button "Thử lại" ("Try again"). The home page still opens.
  - While a tab with an old version of VaxBook does not let go of the data, the newer version cannot update how it is kept. Every page that reads the data then says "VaxBook đang mở ở một thẻ khác với bản cũ. Hãy đóng các thẻ VaxBook khác rồi thử lại." ("VaxBook is open in another tab with an old version. Close the other VaxBook tabs, then try again."), with "Thử lại" ("Try again"), instead of staying blank. A form that cannot save for this reason puts "Chưa lưu được." ("Not saved.") before that text and keeps what was typed, and a delete dialog puts "Chưa xoá được." ("Not deleted.") before it. The home page still opens.
  - After a newer version of VaxBook has opened the data in another tab: "VaxBook đã có bản mới. Hãy tải lại trang để tiếp tục." ("VaxBook has a new version. Reload the page to continue.") A form puts "Chưa lưu được." ("Not saved.") or, in a delete dialog, "Chưa xoá được." ("Not deleted.") before it, and the profile, dose, pregnancy and disease record forms add "Nội dung bạn nhập trên trang này sẽ mất khi tải lại." ("What you typed on this page will be lost when you reload.") A page that cannot read the data has the button "Tải lại trang" ("Reload the page"). The app never reloads by itself, so what was typed stays on the page until the user reloads.
- No page changes by itself because of another tab: the next page opened shows the change. The one exception is the recommendations page (F05.14), which reads the device again when it becomes visible: nothing is typed there, so nothing can be lost (F05.9).

**F01.3 Transfer guest data to an account**
When a guest signs up / signs in and the browser still has guest data:
1. List each guest profile (nickname, number of doses) with a checkbox, all selected by default.
2. If the account does not yet have "Lưu dữ liệu tiêm chủng" ("Save vaccination data") consent → show the consent screen (F02.3) **before** uploading; if the user does not consent, nothing is uploaded.
3. If the account already has a "Me" profile and the guest data also has a "Me" profile → ask "Hồ sơ nào là bạn?" ("Which profile is you?"); the other profile becomes a family member profile (keeping its nickname). Enforce F03.2 (at most one "Me").
4. Do not automatically merge profiles with the same nickname.
5. Show the summary "Đã chuyển N hồ sơ, M mũi tiêm" ("Transferred N profiles, M dose records"), and only then delete the copy in the browser.
- The transfer is **all or nothing** for the selected profiles; running it again does not create duplicates.
- A disclaimer acceptance ticked while a guest is kept (if it is the same version).
- For each selected profile that is **not "Me"** and belongs to a person aged 18 or older or of unknown age (including a "Me" profile just turned into a family member profile in step 3): show the F03.5 checkbox for each profile before uploading and write a consent record (account, profile). Profiles that are not ticked are deselected and stay on the device.
- Declining the transfer → while signed in, guest data is not shown; Settings has a "Dữ liệu khách trên thiết bị này" ("Guest data on this device") section with "Chuyển vào tài khoản" ("Move to account") and "Xoá" ("Delete") buttons. This hiding rule applies only to accounts that **currently have** "Lưu dữ liệu tiêm chủng" ("Save vaccination data") consent (see F01.5).

**F01.4 Data deletion**
- Delete **a single profile**: deletes all of the profile's vaccination history and state; immediately cancels all unsent reminder emails related to the profile; deletes the profile's notifications. The next batched email is regenerated from the remaining data.
- Delete **the entire account**: as above for every profile of which the account is the sole owner (MVP: all profiles), plus the email, all notifications, pending emails, and consent records.
- User data is **hard deleted**; soft delete (F11.3) applies only to the catalog and rules.
- System logs store only internal identifiers, not emails or nicknames.
- **The beta phase has no backups** (SAD, ADR-0007): deleted data is gone immediately; on the other hand, a server incident can cause data loss. The "Về dữ liệu" ("About the data") page states this clearly and recommends using "Tải dữ liệu của tôi" ("Download my data") (F01.7) regularly. Once backups exist (a pre-launch condition, before public launch), this page states how long deleted data still remains in backups.
- Both actions require re-confirmation; after deletion, data cannot be restored. The confirmation dialog has a **"Tải về trước"** ("Download first") button (F01.7).
- For a guest, the confirmation for one profile asks "Xoá hồ sơ “Bé Na”?" ("Delete the profile “Bé Na”?") and says "Toàn bộ lịch sử tiêm của hồ sơ này sẽ bị xoá và không khôi phục được." ("All vaccination history of this profile will be deleted and cannot be restored."). The delete and cancel buttons are "Xoá hồ sơ" ("Delete profile") and "Huỷ" ("Cancel"). Afterwards: "Đã xoá hồ sơ “Bé Na”." ("Profile “Bé Na” was deleted.") In every delete dialog of a guest, "Huỷ" or the Esc key changes nothing. A double click on the button that opens the dialog does not confirm it. The second click of a double click on the page before, on "Lưu" ("Save") for example, does not open it. A deleted profile does not come back when a form that was still open for it is saved: the form stays and says "Chưa lưu được vì hồ sơ này đã bị xoá." ("Not saved, because this profile was deleted.")
- The guest dialog that deletes a profile has "Tải về trước" ("Download first") between "Huỷ" ("Cancel") and "Xoá hồ sơ" ("Delete profile"). The delete-all dialog has it in the same place when there is at least one profile. A download is optional and leaves the dialog open (F01.7). The app can open the file again as guest data (F01.7). The check on real phones (#6) still comes before offering the guest web to real users.

**F01.5 Withdraw "Lưu dữ liệu tiêm chủng" ("Save vaccination data") consent**
- Withdrawing consent → deletes all profiles and vaccination history on the server (as in F01.4), **keeps the account** (only the email and settings remain).
- Before withdrawing, the user can choose to **keep a copy on the device** as guest data (F01.2); the dialog has a "Tải về trước" ("Download first") button (F01.7).
- After withdrawing consent (or when the save consent was not ticked per F02.3), the user **stays signed in but uses the app as in guest mode**: guest data on the device, including the copy just kept, is shown and used as in F01.2. Signing out does **not** delete this copy.
- To save to the account again, the user must consent again → runs the F01.3 transfer flow.
- Settings has a **"Quyền riêng tư"** ("Privacy") section that lists each consent (save data, reminder emails, per-family-member-profile consent — F03.5) with its consent date, and allows withdrawing each one. Every consent / withdrawal writes a consent record with the text version.
- Withdrawing consent for **a single profile** (F03.5) → deletes that profile on the server, like deleting a single profile (F01.4); the dialog has a "Tải về trước" ("Download first") button (F01.7).

**F01.6 Change email**
- While signed in: enter the new email → confirm with an OTP sent to the new email → send a neutral notification to the old email.
- The operator **does not recover accounts manually** (identity is hard to verify, and it is easy for someone to impersonate the user to obtain health data). State this clearly on the "Về dữ liệu" ("About the data") page and in Settings.

**F01.7 Download my data**
- Export all profiles and vaccination history to a **structured file**; also available to guests. The file is for VaxBook to read back (diseases and vaccines are identifiers, not names; F09 is the readable version) and keeps what rebuilding the profiles needs: it opens as guest data (F01.2), which F01.3 moves to an account. It holds no email, consent records, reminder settings or disclaimer acceptance, so it can be given to someone else, and opening it is not that person's consent or acceptance. On step 1 (F02) and on the profile list, even when it is empty, "Mở tệp dữ liệu" ("Open a data file") opens the page of that name. It says "Các hồ sơ trong tệp sẽ được thêm vào thiết bị này. Hồ sơ đã có trên thiết bị được giữ nguyên." ("The profiles in the file will be added to this device. Profiles already on the device stay as they are."). Choose "Tệp đã tải về từ VaxBook" ("The file downloaded from VaxBook"), then "Mở tệp" ("Open the file"). "Huỷ" ("Cancel") goes to the profile list. With no file it says "Hãy chọn tệp." ("Choose a file."). A file over 20 MB, an unreadable file, an unsupported version, or a file with an invalid shape or value, a repeated ID, or conflicting records is refused as a whole and says "Không đọc được tệp này. Hãy chọn tệp đã tải về từ VaxBook. Nếu đã chọn đúng tệp, hãy tải lại trang rồi thử lại." ("This file cannot be read. Choose the file downloaded from VaxBook. If this is the right file, reload the page and try again."). Opening adds only profiles whose IDs are absent on the device, all in one transaction. The current copy stays, regardless of the age of the file. On the list the summary says "Đã thêm 2 hồ sơ, 5 mũi tiêm." ("Added 2 profiles, 5 dose records.") or "Không có hồ sơ nào được thêm." ("No profile was added."). It lists identical copies as "Đã có sẵn trên thiết bị: “Mẹ”." ("Already on the device: “Mẹ”."). If the "Me" profile of the file becomes a family member (F03.2), it says "Đã thêm “Tôi” như người thân. Nếu cần, hãy sửa biệt danh để khỏi nhầm." ("Added “Tôi” as a family member. If needed, change the nickname to avoid a mix-up."). Each different copy gets its own line, "Giữ nguyên “Bé Na” trên thiết bị (5 mũi tiêm), khác với bản trong tệp tạo ngày 27/12/2026 (7 mũi tiêm)." ("Kept “Bé Na” on the device (5 dose records), which differs from the copy in the file made on 27/12/2026 (7 dose records)."). After those lines it says once "Muốn dùng bản trong tệp, hãy xoá hồ sơ đó trên thiết bị rồi mở lại tệp." ("To use the copy in the file, delete that profile on the device, then open the file again.").
- The "Tải về trước" ("Download first") button appears in the delete-profile, delete-account and withdraw-consent dialogs. It always downloads that file with every profile, also when one profile is being deleted; to share one person's history, use the printout (F09). For guests, "Tải dữ liệu của tôi" ("Download my data") on the list of profiles and "Tải về trước" ("Download first") in the guest delete dialogs (F01.4) make the data file from the records on the device. The download changes no guest data and keeps the open page and its loaded data in place. After making a file, for example on 27 December 2026, the app says "Đã tạo tệp vaxbook-2026-12-27.json. Hãy kiểm tra xem tệp đã được lưu chưa." ("The file vaxbook-2026-12-27.json was made. Check whether it has been saved.") The browser does not tell the page whether the file was saved. A read failure says "Chưa tạo được tệp. Hãy thử lại." ("The file was not made. Try again.") If an old tab holds the data or a newer version has opened it, it puts "Chưa tạo được tệp." ("The file was not made.") before the corresponding message in F01.2.

### F02 — Getting started (onboarding)

**Home page.** It shows the name VaxBook, "Lưu lịch sử tiêm chủng của bạn và người thân, và xem nên cân nhắc tiêm gì tiếp theo." ("Store the vaccination history of you and your family, and see what to consider getting next.") and "Thông tin chỉ để tham khảo, không thay thế tư vấn của bác sĩ." ("The information is for reference only and does not replace a doctor's advice.") Its button "Bắt đầu" ("Start") leads to step 1, or to the list of profiles (F03.4) when the device already has a profile. The home page opens also when the data on the device cannot be read.

1. **"Bạn muốn theo dõi lịch tiêm cho ai?"** ("Who do you want to track vaccinations for?") — multi-select: `Bản thân` ("Myself") / `Người thân (con, bố mẹ…)` ("Family members (children, parents…)").
   - The choice only determines **the next profile-creation step**; it does not create any "mode" (see F03.4).
   - At least one choice is needed; with none, "Hãy chọn ít nhất một mục." ("Choose at least one.") shows and the step stays. The button is "Tiếp tục" ("Continue").
   - Both choices → the "Me" profile form, then the family member form. One choice → that form only. When a "Me" profile already exists, its form is skipped.
   - The answer is not stored. "Mở tệp dữ liệu" ("Open a data file") below the form opens a data file instead (F01.7).
2. **Disclaimer** — the user must tick *"Tôi hiểu thông tin chỉ để tham khảo, không thay thế tư vấn của bác sĩ"* ("I understand the information is for reference only and does not replace a doctor's advice") before viewing personal recommendations. Applies to guests too.
   - The public version of the age schedule table (F06) and the catalog (F07) **do not require the tick**; the personalized version of F06 and the recommendations are shown only after the tick.
   - The disclaimer text has a **version number**; when the version changes, the user (including guests) must tick again before viewing recommendations.
   - The tick is asked before personal recommendations, not before profiles: profiles (F03) and history (F04) can be entered before it.
   - The recommendations page (F05.14) shows the disclaimer in place of the advice until its current version is accepted. The disclaimer has no address of its own, and profiles, dose records and the page for one disease (F04.6) stay open without it.
   - Its title is "Trước khi xem gợi ý" ("Before you see the suggestions"). It has the box, not ticked, with the sentence above, and the button "Xem gợi ý" ("See the suggestions").
   - Going on without the tick shows "Hãy đánh dấu ô này để xem gợi ý." ("Tick this box to see the suggestions.") at the box. A tick that cannot be stored is told as for a button that saves (F01.2), "Chưa lưu được. Hãy thử lại." ("Not saved. Try again."), and no advice shows.
   - For a guest one tick covers the device, not one profile: the device keeps the accepted version until "Xoá toàn bộ" ("Delete all", F01.2) removes it.
   - The warnings after a save (F04.4) and the automatic exit from "Chưa nhập xong" ("Not finished entering", F03.6) also need the tick, because a warning is personal advice. A save before the tick gives neither, and neither comes later.
3. **Data processing consent** (only with an account) — each item separate, not pre-ticked:
   - Save vaccination data (required to save on the account). The text states clearly that **this is health information (sensitive data)**, and for child profiles: *"Tôi là cha mẹ / người giám hộ của trẻ em mà tôi tạo hồ sơ"* ("I am the parent / guardian of the children I create profiles for").
   - Receive reminder emails (optional).
   - **Not ticking** "Lưu dữ liệu tiêm chủng" ("Save vaccination data") → continue in **guest mode** (F01.2). Withdrawing consent later: see F01.5.
4. Create the first profile (F03), including the history status question (F03.6).

### F03 — Vaccinee profiles

**F03.1 Fields** Do not ask for province or city when creating or editing a profile. For TCMR vaccines in gradual rollout, show the local availability notice in F05.4a.
| Field | Required | Notes |
|---|---|---|
| Nickname | Yes | E.g. "Tôi" ("Me"), "Mẹ" ("Mom"), "Bé Na" ("Baby Na"). No real full name needed |
| Date of birth | No | 4 levels: full date / month-year / year only / not entered |
| Sex | No | Male / Female / blank |
| Pregnancy flag | No | Not on the profile form: it has a page of its own (F05.6, F05.7) |
| History status | Yes | See F03.6 (the option "Không nhớ lịch sử thời nhỏ" ("I don't remember my childhood history") → F04.5) |

- **Birth date.** It is chosen as "Đủ ngày, tháng, năm" ("Full date"), "Chỉ tháng và năm" ("Month and year only"), "Chỉ năm" ("Year only") or "Không nhập" ("Not entered"), and typed. Changing the choice and back keeps what was typed, and a box that is not shown is not checked. A day or month may be typed without a leading zero. The boxes have the hint "Năm gồm 4 chữ số." ("The year has 4 digits.")
- **Refused birth dates:** a day that does not exist, a year outside 1900 to 2199, and a date wholly after today (the current month and the current year are accepted). "Today" is the date in Vietnam.
- **Errors.** A refused save keeps every typed value and says in text what to do:
  - an empty nickname, or one of spaces only: "Hãy nhập biệt danh." ("Enter a nickname.")
  - an empty or half-filled date: "Hãy nhập ngày sinh, hoặc chọn “Không nhập”." ("Enter the date of birth, or choose “Not entered”.")
  - a day that does not exist: "Ngày này không có thật. Hãy kiểm tra lại, hoặc chọn mức ít chi tiết hơn." ("This date does not exist. Check it, or choose a less detailed level.")
  - a year that does not have 4 digits, or is before 1900: "Năm cần đủ 4 chữ số, từ 1900 trở đi." ("The year needs 4 digits, from 1900 on.")
  - a date wholly after today, including a year after 2199: "Ngày sinh không thể sau hôm nay." ("The date of birth cannot be after today.")
  - no history status chosen: "Hãy chọn một mục." ("Choose one.")
- After a profile is saved the app says "Đã lưu hồ sơ “Bé Na”." ("Profile “Bé Na” was saved.")

**F03.2 "Me" profile (self profile)**
- Optional: created only when the user picks "Bản thân" ("Myself") during onboarding or adds it later in settings.
- Each account, and the data of a guest on one device, has **at most one** profile marked "Me". A second one is refused: "Thiết bị này đã có hồ sơ của bạn." ("This device already has your profile.") Opening a file also keeps that limit. If it would add a "Me" profile and the device already has one, the new one becomes a family member. Otherwise the form asks "Hồ sơ “Tôi” trong tệp là của bạn hay của người khác?" ("Is the profile “Tôi” in the file yours or someone else's?") with "Của tôi" ("Mine") and "Của người khác" ("Someone else's"), which makes it a family member. While the device has no "Me" profile, it waits for an answer before adding any profiles. If another tab adds a "Me" profile meanwhile, opening adds the file's "Me" as a family member even without an answer. Submitting without an answer while one is needed says "Hãy chọn một mục." ("Choose one option.").
- The "Me" profile addresses the user as "bạn" ("you"); family member profiles use the nickname ("Bé Na nên tiêm…" ("Bé Na should get…")).

**F03.3 Information completeness**
- Each profile shows a "Độ đầy đủ thông tin" ("Information completeness") indicator and suggests which fields to fill in for more accurate recommendations.
- For children under 2 years old without a full date of birth: a gentle reminder "Nên nhập ngày sinh đầy đủ cho trẻ nhỏ" ("You should enter the full date of birth for young children") (not required).

**F03.4 Personal / family UI — inferred automatically, no toggle**
- **1 profile** → personal UI: goes straight to that profile's recommendations page; no profile switcher; a small link "+ Thêm người thân" ("+ Add family member").
- **≥ 2 profiles** → family UI: a "Tổng quan gia đình" ("Family overview") page with a card per person, sorted by attention level (number of overdue / due items); has a profile switcher. ⚪ "Chưa nhập" ("Not entered") items (F03.6) and items in blocks outside the 5 buckets (F05.4a, including "Chưa tới lịch tiêm" ("Not yet scheduled")) **do not count** toward the attention level.
- Deleting profiles down to 1 → automatically returns to the personal UI.
- Settings has a **"Người thân"** ("Family members") section to add / edit / delete profiles.
- Until the family overview exists, the app lands on the list of profiles, also with one profile. It holds that add / edit / delete section: "+ Thêm người thân" ("+ Add family member") and, while there is no "Me" profile, "+ Thêm hồ sơ của bạn" ("+ Add your profile").
- The list shows for each profile how many dose records it has, "3 mũi tiêm" ("3 doses"), also when there are none ("0 mũi tiêm"), and a link "Lịch sử tiêm" ("Vaccination history") to them (F04.1). It also links each profile to its recommendations, "Gợi ý tiêm" ("Vaccination suggestions", F05.14).

**F03.5 Confirmation when creating a profile or updating the birth date for another adult**
- For a profile other than **"Me"**, require confirmation if the person is **aged 18 or older today** from the earliest possible birth date, or if no birth date was entered. Check on creation and when the birth date changes on a profile without this consent. Show a required, unchecked checkbox — *"Tôi là người giám hộ, hoặc đã được người này đồng ý cho lưu thông tin tiêm chủng"* ("I am the guardian, or this person has consented to storing their vaccination information").
- Child profiles use the general confirmation in F02.3.
- A guest is not asked: the profile stays on the device (F01.2). The question comes when the profile is moved to an account (F01.3).
- Store **consent records per (account, profile) pair** from the MVP onward — this is also the foundation for transferring / splitting profiles later (§6).

**F03.6 History status when creating a profile** (distinguishing "not entered" from "not vaccinated")
- A **required** question when creating a profile, with three options:
  1. **"Đã có mũi tiêm, tôi sẽ nhập"** ("I have had doses, I will enter them") → the profile is in the **"Chưa nhập xong"** ("Not finished entering") state: only milestones with a due date **before the moment the user picks this option** that have no record show ⚪ "Chưa nhập — kiểm tra sổ tiêm" ("Not entered — check the vaccination record"), and do not become 🔴. Milestones with a due date after that moment are calculated normally per F05.4. The profile leaves this state when the user taps **"Tôi đã nhập xong"** ("I have finished entering"), or by itself after a save when nothing is left to enter (**the automatic exit**, below). A disease is pending while an assessment of it is ⚪ "Chưa nhập" ("Not entered") at either end of the birth-date range. For this the engine also evaluates both readings of a possibly additional dose (F05.2), counted and set aside. A milestone due before the moment the option was picked under either reading counts as ⚪ "Chưa nhập" ("Not entered") here too, so the disease stays pending. This is checked **per milestone, not per disease**: entering dose 1 of a 3-dose series leaves the disease pending while dose 2 is still ⚪ "Chưa nhập" ("Not entered").
  - A disease stops being pending when none of its milestones is ⚪ "Chưa nhập" ("Not entered"): its doses are recorded, it has a history declaration (F04.2 level 5, quick button below), an active acknowledged declaration (F04.6), or it is certainly out of age (F05.11 layer 5). Milestones after a level-4 dose are not pending. An acknowledged record says nothing about which doses were given, so the automatic exit does not count it.
  - The engine returns the list of diseases still pending, so the server and the client read one field. The list alone does not decide the automatic exit. It is computed before the suspension (F11.8) and pregnancy (F05.7) blocks are applied, so a suspension neither keeps nor releases a disease. A pregnancy can add one, because it can change which series count (F05.7).
  - A profile without a date of birth leaves the state only through the "Tôi đã nhập xong" ("I have finished entering") button.
  - A profile in "Chưa nhập xong" ("Not finished entering") must carry the time the option was chosen; without it the input is invalid (F05.1). The time counts as its calendar day in Vietnam time, and "before" is strict: a milestone due on that day is computed normally. A milestone is due before that moment when it is due before it under the rules of any version the result was checked against (F05.1); the same holds for the creation date of a "chưa rõ" ("unknown") declaration (F04.2).
  2. **"Không nhớ lịch sử thời nhỏ"** ("I don't remember my childhood history") → F04.5.
  3. **"Chưa tiêm mũi nào"** ("Not vaccinated with any dose yet") → the engine treats the person as unvaccinated and calculates normally.
- **Adult profiles past the childhood series age, with option 1 or 2** (adult: aged at least 18 today from the latest possible birth date) (option 3 is calculated normally and may show 🔴): for past milestones of diseases that are still within age and have no record, show ⚪ "Bạn đã từng tiêm chưa?" ("Have you ever been vaccinated?") (with option 1 it replaces the "Chưa nhập" ("Not entered") label; with option 2 it sits in the "Nên hỏi bác sĩ hoặc xét nghiệm" ("Ask a doctor or get tested") bucket of F04.5) with quick buttons **Đã tiêm / Chưa tiêm / Không nhớ** (Vaccinated / Not vaccinated / Don't remember) on the recommendations page (F05.14). It becomes 🔴 only when the user picks "Chưa tiêm" ("Not vaccinated"). "Đã tiêm" ("Vaccinated") creates a level-4 dose record; "Không nhớ" ("Don't remember") creates a disease declaration "chưa rõ" ("unknown") (level 5); "Chưa tiêm" ("Not vaccinated") creates a disease declaration **"đã xác nhận chưa tiêm"** ("confirmed not vaccinated") → the engine calculates normally (may show 🔴). These can be cancelled like an F04.6 record. The two declarations are **history declarations** (F04.6): when that disease has dose records, the dose record data takes precedence; they in turn take precedence over the history status. Diseases that are certainly out of age (e.g. Rota, Hib for an adult) get no quick button and go to the "Không còn trong độ tuổi tiêm" ("No longer within the vaccination age") block (F05.11).
  - **Which items have the buttons.** A ⚪ item whose `NOT_ENTERED` or `FORGOT_CHILDHOOD` carries `variant: everVaccinated`, without `SUSPENDED`. The recommendations page takes this from the engine's output alone and reads no age, status or date for it. A child, a disease certainly out of age, one with a dose, one with a "chưa rõ" ("unknown") or "đã xác nhận chưa tiêm" ("confirmed not vaccinated") record, a suspended one and every item in a block get none. The engine keeps the mark on a suspended disease and in "Trong thai kỳ" ("During pregnancy") and "Đã ghi nhận" ("Recorded"), but nothing is asked there.
  - **Whom the question addresses.** The "Me" profile reads "Bạn đã từng tiêm chưa?" ("Have you ever been vaccinated?"). Any other profile is asked by its nickname, "“Mẹ” đã từng tiêm chưa?" ("Has “Mẹ” ever been vaccinated?"): "Bạn" ("you") on a mother's profile would collect the wrong person's history (F03.2). The accessible names of the buttons add the disease: "Đã tiêm, Sởi" ("Vaccinated, Measles"), "Chưa tiêm, Sởi" ("Not vaccinated, Measles"), "Không nhớ, Sởi" ("Don't remember, Measles"). Each disease is asked on its own, because one answer for all of them would make a certain statement about diseases that nobody has read.
  - **What a tap stores**, with no confirmation:
    - "Đã tiêm": a dose record of level 4 (F04.2) for this one disease and nothing else, as the dose form stores it. Its ID is a UUIDv7 made when the question shows, one for each disease (SAD §6.3).
    - "Chưa tiêm" stores the "đã xác nhận chưa tiêm" record and "Không nhớ" the "chưa rõ" record, as the page for one disease does, with the day in Vietnam (F04.6).
    - An ended postponement does not stop the question. "Chưa tiêm" and "Không nhớ" replace it, as every new record does; beside the dose of "Đã tiêm" it stays and has no effect.
  - **Undoing an answer.** "Đã tiêm" by deleting that dose in "Lịch sử tiêm" ("Vaccination history"), the other two with "Sửa ghi nhận" ("Change the record") on the item and "Xoá ghi nhận này" ("Delete this record"). The question then comes back, as long as the history status is still option 1 or 2. After the automatic exit (below) it is neither: the item is computed normally, often 🔴, and the question is back only when the status is set back to "Đã có mũi tiêm, tôi sẽ nhập" ("I have had doses, I will enter them"). No button has a pressed state: the question goes with its answer, and the status line says what was stored (F05.14). After that the item says the choice in text (F05.13). Only a disease that one dose completes does not, as it is then in "Đã hoàn thành" ("Completed"): there "Lịch sử tiêm" ("Vaccination history") shows the dose.
  - **An answer is stored only while its question stands.** The transaction that writes checks that the disease has no dose, and has the same record as when the page showed the question, or none. Otherwise nothing is stored, the page shows the current state, and the item says "Chưa lưu, vì thông tin về Sởi vừa thay đổi ở một thẻ khác. Hãy xem lại gợi ý." ("Not saved, because the information about Measles has just changed in another tab. Look at the suggestion again.") So a tab that is behind cannot add a dose with no remembered date beside a dated one, which can make a series read as complete, or replace "Bác sĩ khuyên không tiêm" ("Doctor advised not to vaccinate").
  - **The same answer again is a success** that changes nothing, with its usual text: the disease has the dose with this ID and no other, or no dose and a record of this kind. So a double tap or a double Enter does not read as not saved.
  - **A write that fails** stores nothing, the question stays, and the item tells it as a button that saves does (F01.2): "Chưa lưu được. Hãy thử lại." ("Not saved. Try again."), and its other forms for another version of VaxBook. A profile deleted in another tab does not come back: "Chưa lưu được vì hồ sơ này đã bị xoá." ("Not saved, because this profile was deleted.")
- "Chưa tiêm mũi nào" ("Not vaccinated with any dose yet") can also be recorded for one disease, on the page for one disease (F04.6), for every profile. An adult's tetanus that is 🟠 on assumed basic doses (F05.12) never gets a quick button, so without this nobody could correct the assumption.
- This option can be changed in profile settings. The edit form offers the three options above, and also "Tôi đã nhập xong" ("I have finished entering") only when that is the stored status.
- For a guest, "Tôi đã nhập xong" ("I have finished entering") is a button on the profile's "Lịch sử tiêm" ("Vaccination history") page (F04.1), shown only while the profile is in "Chưa nhập xong" ("Not finished entering"). It stores the new state with today's date in Vietnam, and the app says "Đã lưu hồ sơ “Bé Na”." ("Profile “Bé Na” was saved.") It does not replace a status that another tab has changed in the meantime. When that fails, the page says "Chưa lưu được. Hãy thử lại." ("Not saved. Try again."), and after a newer version it says what a form says (F01.2) without the sentence about what was typed, because nothing is typed there. The edit form can set the status back, so a tap by mistake can be undone. The button goes away once the status is stored, and the page takes no tap for half a second after that, so the second tap of a double tap does not press the link that moves into its place. The same holds when the page opens and when the names of the diseases arrive, which move what is below them.
- The recommendations page (F05.14) says that the profile is in this state: "Hồ sơ này ở trạng thái “Chưa nhập xong”, nên mũi còn thiếu có thể đã quá hạn mà chưa hiện là quá hạn. Khi đã nhập đủ các mũi, hãy chọn “Tôi đã nhập xong” trong “Lịch sử tiêm”." ("This profile is “Not finished entering”, so a missing dose can be overdue without showing as overdue. Once every dose is entered, choose “I have finished entering” in “Vaccination history”.")
- **The automatic exit.** A wrong entry or a record can empty the list of pending diseases too early, and after an exit a missing dose can show as overdue. So the safe side is to stay, and the list alone does not decide.
  - **Which saves can lead to it:** adding or editing a dose with the dose form, a quick answer, and "Không nhớ đã tiêm hay chưa" ("Does not remember whether vaccinated") or "Chưa tiêm mũi nào" ("Not vaccinated with any dose yet") on the page for one disease (F04.6). The four acknowledged records cannot, because they do not say which doses were given. Nothing else does: not opening a page, a new day, a new rule set version or a rollback, a suspension, the disclaimer tick, a change of the profile, or the deletion of a dose or a record.
  - **How it is judged:** two more calls of the engine on the profile as the save leaves it, one with the status "Chưa nhập xong" ("Not finished entering") and one with "Tôi đã nhập xong" ("I have finished entering"). Both leave out what can hide a missing dose: the suspensions, the pregnancy, the acknowledged records, and a history record of a disease that has a dose. An active postponement therefore holds the exit back while the dose is missing. Unless the profile's sex is male, the same two calls run once more with a pregnancy that starts today, for condition 4.
  - **It needs all of these:**
    1. the status is "Chưa nhập xong" ("Not finished entering") and the profile has a birth date;
    2. the engine returns no pending disease, both for the profile as it is after the save and in the first of the two calls, and no dose is for a disease that the current rule set does not have (F04.1), about which the engine judges nothing. A known limit: a disease without a dose that is too old to start is not pending (F05.11 layer 5), so a family that enters a baby's rota doses last can see the exit before them;
    3. in the first of the two calls, no disease with a dose is ⚪, unless `PREVIOUS_DOSE_DATE_UNKNOWN` is its only reason among those that F05.13 places on ⚪ alone; and none has `IMPLIED_EARLIER_DOSES`. Such an entry is likely to be corrected. A dose without a remembered date does not hold the exit back, because it counts as entered. This is one rule for every such code, also a later one, and it reads codes, not the lines of the page, which a suspension hides. Where the user can correct nothing, the profile stays in this state and the button remains;
    4. both calls give every disease the same bucket or block and the same next dose. The engine answers this, not a rule of the app. It holds back, for example, an adult whose tetanus is 🟠 on assumed basic doses (F05.12): the disease is not pending, and in "Tôi đã nhập xong" ("I have finished entering") it would be 🔴 as a first dose. It must hold with the pregnancy too. A pregnancy that is recorded later leaves out the live vaccines (F05.7), and another schedule can then count, one that was due long ago: ⚪ "Chưa nhập" ("Not entered") if the profile has stayed, 🔴 after an exit.
  - **It is part of the save.** One transaction writes the dose or the record and the new status, so another tab cannot change the profile between the check and the exit. The status changes only if it is still "Chưa nhập xong" ("Not finished entering") then, and `historyStatusAt` takes today in Vietnam, as with the button. A save that fails changes neither.
  - **Only with the tick and a ready engine.** The web app judges only when the current version of the disclaimer is accepted (F02.2), read in the transaction that writes, and the engine is loaded for today in Vietnam: an engine of an earlier day may not know today's rules or suspensions. Otherwise, and when a call of the engine breaks off, the save is stored as usual, the status does not change, and no exit comes later for that save. A save that warns (F04.4) never leads to the exit. Nor does a form that the user leaves, for example with "Huỷ" ("Cancel"), while its save is still running, or a quick answer whose page the user leaves meanwhile: what was given can still be stored, but nobody would read the message.
  - **The message.** After a save that took the profile out of the state, the status line of the page it leads to says, below the text of the save: "VaxBook không thấy còn mũi nào cần nhập, nên hồ sơ đã chuyển sang “Tôi đã nhập xong”. Từ nay mũi còn thiếu có thể hiện là quá hạn. Nếu vẫn còn mũi chưa nhập, hãy vào “Sửa hồ sơ” và chọn lại “Đã có mũi tiêm, tôi sẽ nhập”." ("VaxBook sees no dose left to enter, so the profile has changed to “I have finished entering”. From now on a missing dose can show as overdue. If some doses are not entered yet, go to “Edit profile” and choose “I have had doses, I will enter them” again.") That page is "Lịch sử tiêm" ("Vaccination history") after a dose, and the recommendations after a quick answer or a record.
  - The account API does not do this yet. When it does, it follows the same rule.

### F04 — Vaccination history

**F04.1 Entering a dose record**
| Field | Required | Notes |
|---|---|---|
| Disease | Yes | Select one or more diseases of the rule set |
| Product | No | One catalog product, a typed name, or neither. Choosing a product pre-fills diseases from its catalog entry. The user can add or remove any disease. For a disease the product does not list, the dose counts as a dose of unknown product (F05.3) |
| Vaccination date + precision | Yes (precision) | See F04.2 |
| Dose number | No | Inferred **per disease** of that dose from chronological order (e.g. the first 6in1 dose is hepatitis B dose 2 but Hib dose 1); the user can enter it, and only an entered number is shown on the dose record. If the dose number the user enters is greater than the number of records → treat the earlier doses as existing at level 4 (**implied doses**, F04.2). Unnumbered level-4 doses fill the gaps below an entered number before any dose is implied, and doses are implied only up to the dose count of the longest series chosen for the disease. The recommendation tells the user when doses are counted without a record: "Tính như đã tiêm mũi 1, 2 dù chưa có trong lịch sử — kiểm tra lại số thứ tự mũi" ("Counted as if doses 1, 2 were given, although they are not in the history — check the dose numbers") |
| Vaccination site | No | Free text, with the suggestions TCMR, VNVC, Long Châu and "Nước ngoài" ("Abroad") |
| Lot number | No | |
| Notes | No | |

- Allow dose records with a product **outside the catalog** (e.g. vaccinated abroad): enter a free-text name and select the corresponding diseases.
- For an **information-only** disease (`scheduling` is `infoOnly` or `pregnancyInfoOnly`), the notice *"VaxBook không nhắc lịch cho bệnh này, hãy theo lịch hẹn của cơ sở y tế"* ("VaxBook does not send reminders for this disease; follow the appointment schedule of your healthcare facility") stands below the disease while it is ticked, including when the vaccine choice ticks it or the form opens with a stored dose. The notice has no close button and is told again after every save (F04.4), so it cannot be skipped. Saving needs no confirmation of the notice. The dose goes into the vaccination history. Recommendations list the disease in "Chỉ lưu trữ" ("Record only", F05.4a) or, for `pregnancyInfoOnly` while pregnant, in "Trong thai kỳ" ("During pregnancy", F05.7).
- **No** vaccination record photo upload in the MVP.
- **The pages.** Each profile has a page "Lịch sử tiêm" ("Vaccination history"), reached from the list of profiles (F03.4) by a link of the same name. It shows the profile's nickname, its dose records, "Thêm mũi tiêm" ("Add a dose"), "Về danh sách hồ sơ" ("Back to the list of profiles"), the link "Sửa hồ sơ" ("Edit profile") and the link "Gợi ý tiêm" ("Vaccination suggestions") to the profile's recommendations (F05.14). With no dose record it says "Chưa có mũi tiêm nào." ("No doses yet.") Each dose has "Sửa" ("Edit"), which opens the page "Sửa mũi tiêm" ("Edit dose"). The pages that add and edit a dose show the nickname too, so that a dose goes into the right profile.
- **The form** starts with "Tên vaccine" ("Vaccine name"), then "Bệnh" ("Disease"), with "Chọn mọi bệnh mà mũi này phòng. Nếu một buổi tiêm hai vaccine, hãy nhập thành hai mũi." ("Choose every disease this dose protects against. If two vaccines were given at one visit, enter them as two doses."). The other fields are "Ngày tiêm" ("Vaccination date", F04.2), an optional number for each checked disease as in "Mũi thứ mấy, Ho gà" ("Which dose, Pertussis"), "Nơi tiêm" ("Place"), "Số lô" ("Lot number") and "Ghi chú" ("Note"). Unticking a disease and ticking it again keeps its typed number. A number is saved and checked only for a ticked disease. Text is trimmed and blank text is left out.
- **The vaccine.** The select starts with "Không rõ tên vaccine" ("Vaccine name not known"), selected for a new dose with no diseases checked, then "Vaccine khác (tự nhập)" ("Another vaccine, typed"), then active products in rule set order. With an active product to offer, the select says "Khi chọn một vaccine trong danh sách, VaxBook đánh dấu sẵn ở dưới các bệnh mà vaccine đó phòng. Hãy đối chiếu với sổ tiêm." ("When you choose a vaccine from the list, VaxBook ticks below the diseases it protects against. Compare with the vaccination record."). Choosing a different catalog product ticks its diseases. An edit opens with the saved diseases and restores them when the saved vaccine, no vaccine or a typed name is chosen, subject to edits by hand. Saved diseases outside the saved product's list count as hand-ticked. Hand ticks carry across choices. An untick removes a hand tick and keeps the disease unticked only under the choice where it was unticked. Only checked diseases are saved. "Vaccine khác (tự nhập)" ("Another vaccine, typed") shows "Nhập tên vaccine" ("Type the vaccine name"). When an active product is offered, that field says "VaxBook không tự đối chiếu tên này. Nếu vaccine có trong danh sách ở trên, hãy chọn ở đó." ("VaxBook does not match this name by itself. If the vaccine is in the list above, choose it there."). The text stays while the form is open and is read only for that choice. A blank name stores neither a product nor a name. A saved retired product appears in its place in the list, and a saved ID missing from the rule set appears just after the first two choices. Their labels appear below the select (F11.3). The old catalog stays visible in an open tab until it is loaded again.
- **The list** shows the newest dose first and doses without a date last. Within one month or one year, a dose dated only by that month or year comes after those dated more precisely. A date reads "15/03/2020", "03/2020", "2020" or "Không nhớ ngày" ("Date not remembered"). Each dose shows its diseases and date. The vaccine line shows a typed name, an active product name, a retired product name with its label or the label of a missing product (F11.3). A dose with neither a product nor a typed name has no vaccine line. A dose number is shown only where the user entered one, as in "Ho gà (mũi 2)" ("Pertussis (dose 2)"). The recommendations name a recorded dose by date (F05.13) and give it no number, and the app does not work one out.
- **Disease names** come from the current rule set. A disease the rule set no longer has is listed as "Không còn trong danh mục" ("No longer in the catalog"). On the edit form it stays chosen under that name, so saving keeps it unless the user unticks it, and the dose can be deleted. It cannot be chosen for a dose that does not have it. The recommendations page (F05.14) has no suggestion for such a disease, shows the results for the others and says "Có mũi tiêm cho bệnh không còn trong danh mục, nên không có gợi ý cho bệnh đó." ("There are doses for a disease no longer in the catalog, so there is no suggestion for it.")
- **Without the disease list.** Stored doses show at once, with dates and typed vaccine names. Disease names and the vaccine line for a saved product follow when the rule set arrives. While the list loads the page says "Đang tải danh sách bệnh…" ("Loading the list of diseases…"). If it cannot load, it says "Không tải được danh sách bệnh. Dữ liệu của bạn vẫn còn trên thiết bị này." ("The list of diseases could not be loaded. Your data is still on this device."), with "Thử lại" ("Try again"). The form shows the same notice where diseases are chosen. A new dose needs the list. A saved dose can still be edited and keeps its diseases and numbers. The select is absent. A typed name can be edited in "Nhập tên vaccine" ("Type the vaccine name"). For a saved product the form says "Tên vaccine đã lưu vẫn được giữ." ("The saved vaccine name is kept."). If the form showed no vaccine field, a save keeps the vaccine as it is in the write transaction, including a change from another tab. Trying again keeps what was typed. The typed-name field and its focus stay when the list arrives.

**F04.2 Vaccination date precision (5 levels)**
| Level | Meaning | Handling in the recommendation engine |
|---|---|---|
| 1 | Exact date | Calculated normally |
| 2 | Remembers month/year only | Treated as **end of month** (capped at today) when calculating the next dose |
| 3 | Remembers year only | Treated as **end of year** (capped at today) when calculating the next dose |
| 4 | Does not remember when, but certain it was given | Counts as an existing dose. If it may be the latest dose, the due date of the following dose cannot be calculated → ⚪ "{mũi}: cần kiểm tra sổ tiêm / hỏi bác sĩ" ("{dose}: check the vaccination record / ask a doctor"; {mũi} names the dose, F05.13), unless the disease is certainly out of age (F05.11). For a periodic booster after a level-4 last dose, the rule's unknown-last-dose behavior applies instead (F05.12). A dated dose after it is trusted (F05.10) |
| 5 | Does not remember whether vaccinated or not | No dose record is created; create a **disease declaration = "chưa rõ" ("unknown")** for the profile (a history declaration, F04.6; DiseaseDeclaration, §5) → recommendation with the note "Chưa rõ đã tiêm hay chưa — bác sĩ có thể chỉ định xét nghiệm kháng thể hoặc tiêm bù" ("Unclear whether vaccinated — a doctor may order an antibody test or catch-up vaccination"). It covers only milestones whose due date is **before the date the declaration was created**. Later milestones are calculated normally only when dose 1 falls due on that day or later: a disease without a dose whose dose 1 was due before it stays ⚪ also when a later dose of its series falls due, an adult's booster aside (F05.12). While pregnant the note is another sentence (F05.13) |

The date of a dose record is chosen and typed as a birth date is (F03.1): "Đủ ngày, tháng, năm" ("Full date", level 1, chosen at first), "Chỉ tháng và năm" ("Month and year only", level 2), "Chỉ năm" ("Year only", level 3) or "Không nhớ ngày, nhưng chắc chắn đã tiêm" ("Date not remembered, but certainly vaccinated", level 4). Level 5 is not a date of a dose record but a disease declaration, so the dose form does not offer it; it is entered on the page for one disease (F04.6), and by an adult also with "Không nhớ" ("Don't remember") on the recommendations page (F03.6).

A recommendation is labeled **"⚠️ dựa trên thông tin ước lượng"** ("⚠️ based on estimated information") exactly when the engine marks it `estimated`: it rests on a birth date that is not a full date or not entered, on a level 2–4 or implied dose of the disease, or on a series that counts as complete although a dose names a vaccine outside the catalog (`PRODUCT_NOT_IN_CATALOG`), or it is a booster assumed due because the last dose is unknown (F05.12). A level-5 declaration adds no label: it gives a ⚪ that says so itself. A suspended item shows no label (F05.13).

Estimated date conventions:
- A level 2–3 dose has the date range **[period start, min(period end, today)]**. This today-capped range is used alike for ordering, for dose validation (F05.10) and for calculating the next dose.
- The converted date used when calculating the next dose = the end of that range = **min(end of month / end of year, today)**.
- When ordering doses, an estimated dose uses its range; if it overlaps another dose, the overlap is resolved only when every overlapping dose has a dose number the user entered; otherwise the result for that disease is ⚪ (`OVERLAPPING_ESTIMATED_DATES`). Dose numbers entered by the user that conflict with each other → ⚪ `NUMBERING_CONFLICT`.
- Level-4 and implied doses: a **numbered** level-4 dose sits at its number. An **unnumbered** level-4 dose counts toward the number of doses given but has no position in the chronological order; if it may be the latest dose, the next dose is ⚪ `PREVIOUS_DOSE_DATE_UNKNOWN` (subject to precedence, F05.11).
- If dose 1 is level 4 or implied and a rule is anchored on the first dose (e.g. HPV 0-2-6), the earliest dated dose stands in for the first-dose date (this can only push dates later, so it is safe per P1); the result is labeled estimated, reason `FIRST_DOSE_DATE_ASSUMED`.

**F04.3 Switching vaccine type mid-series**
- The warning "Đổi loại vaccine giữa chừng — hỏi bác sĩ" ("Vaccine type switched mid-series — ask a doctor") **only appears** when the disease has a **"same-product requirement"** rule (a disease-level Rule, entered by the admin with a citation, e.g. Rota), and only when two or more distinct **known** products (catalog or retired) appear among the disease's doses that are neither allowed additional doses nor possibly additional ones (F05.2). An unknown or off-catalog product does not trigger it on its own. The warning is informational and does not change the bucket.
- Valid combinations (e.g. monovalent birth-dose hepatitis B + 6in1) do not trigger a warning (see "allowed additional dose", F05.2).

**F04.4 Editing / deleting dose records and input validation**
- Edit or delete individual doses (deletion requires confirmation); recommendations are recalculated immediately.
- **Block saving** when: the vaccination date is in the future; the vaccination date is definitely before the date of birth (compared using the precision of both).
- **Allow saving with a warning** when: the interval is shorter than the minimum; the dose was given after the maximum age; the dose number the user entered conflicts with chronological order. Effects on recommendations: see F05.10.
- **Warnings after a save.** The dose is stored first and then told about: no question before the save, no wait and no dialog, because a dose from the vaccination book can be right although it looks wrong. To go back, the user chooses "Sửa" ("Edit") on the dose, which the page after the save lists.
  - **Which saves:** adding and editing a dose with the dose form. A deletion warns about nothing. A quick answer (F03.6) needs no warning, because its item is in front of the user.
  - **Against what:** the profile as it was in the transaction that writes, and as it is after it. A warning is a line that an item has after the save and did not have before it, for a disease of the saved dose (for an edit, of the dose before or after it). An edit that changes only the note repeats no warning. An edit from one wrong date to another warns again, because the line holds the date. Changing the vaccine name can also tell a warning again if the line names the vaccine and its text changes.
  - **From which reasons:** `DOSE_INVALID`, `DOSE_POSSIBLY_INVALID`, `DOSE_AFTER_MAX_AGE` and `NUMBERING_CONFLICT`. They are the cases above; the first two also cover a dose given before the minimum age (F05.10). The warning is the line of the item on the recommendations page (F05.13), so a line that the page does not show, because the disease is suspended, recorded, out of age or in "Trong thai kỳ" ("During pregnancy"), is no warning. A line can name another dose than the saved one. A dose after the maximum age gives no warning while the engine cannot tell which vaccine it was, for example a late second rota dose; the recommendation then says "Kiểm tra tên vaccine trong sổ tiêm" ("Check the vaccine name in the vaccination record"). `CHECK_PRODUCT_NAME` and `MIXED_PRODUCTS` give no warning: they concern which vaccine schedule applies. They give no conclusion about an interval, age or dose number.
  - **The texts** show in the status line of "Lịch sử tiêm" ("Vaccination history") after the save, each on its own line. When a known rule set identifies information-only diseases on the saved dose, one line gives their names in rule set order followed by the notice from F04.1. It comes directly after "Đã lưu mũi tiêm." ("The dose was saved."), before "Nên kiểm tra lại:" ("Worth checking again:") and before the automatic exit message. The notice is separate from the warnings and needs neither the engine nor the disclaimer tick. It is told after every save, including an edit of the note alone.

| When | Text |
|---|---|
| always | "Đã lưu mũi tiêm." ("The dose was saved.") |
| with warnings, first | "Nên kiểm tra lại:" ("Worth checking again:") |
| each warning | the disease, then the line of the page: "Ho gà — Mũi tiêm ngày 10/06/2025: có thể sớm hơn khuyến cáo — hỏi bác sĩ có cần tiêm lại không" ("Pertussis — Dose given on 10/06/2025: may have been given earlier than recommended — ask a doctor whether it needs to be repeated"). The same line for several diseases shows once, "Ho gà, Uốn ván — …" ("Pertussis, Tetanus — …") |
| with warnings, last | "Nếu nhập nhầm, hãy chọn “Sửa” ở mũi tiêm cần sửa trong danh sách dưới đây." ("If this was entered by mistake, choose “Edit” on that dose in the list below.") |

  - **No warning** comes before the tick (F02.2), without an engine loaded for today (F03.6), or when a call of the engine breaks off, and none comes later. When the user leaves the form while its save is still running, nothing is told, not on a later page either. A save without a warning promises nothing. The recommendations page (F05.14) works the advice out again after every change.
- **Refused doses.** A refused save keeps every typed value, marks what is wrong and says in text what to do:
  - no disease chosen: "Hãy chọn ít nhất một bệnh." ("Choose at least one disease.")
  - an empty or half-filled date: "Hãy nhập ngày tiêm, hoặc chọn mức ít chi tiết hơn." ("Enter the vaccination date, or choose a less detailed level.")
  - a day that does not exist: "Ngày này không có thật. Hãy kiểm tra lại, hoặc chọn mức ít chi tiết hơn." ("This date does not exist. Check it, or choose a less detailed level.")
  - a year that does not have 4 digits, or is before 1900: "Năm cần đủ 4 chữ số, từ 1900 trở đi." ("The year needs 4 digits, from 1900 on.")
  - a date wholly after today, including a year after 2199: "Ngày tiêm không thể sau hôm nay." ("The vaccination date cannot be after today.")
  - a date wholly before the date of birth: "Ngày tiêm sớm hơn ngày sinh. Hãy kiểm tra lại ngày tiêm hoặc ngày sinh trong hồ sơ." ("The vaccination date is before the date of birth. Check the vaccination date or the birth date in the profile.") A dose dated only by the birth year is accepted, and no dose is refused on this ground when no birth date is entered.
  - a dose number that is not a whole number from 1 to 999: "Số thứ tự mũi là số từ 1 đến 999." ("The dose number is a number from 1 to 999.")
- **A birth date changed later** can put a stored dose before birth. The profile is saved, and the dose is kept and listed; recommendations show its diseases as ⚪ (F05.1). The dose cannot be saved again until its date or the birth date is corrected, and it can be deleted.
- **Saved and deleted.** After a save the app goes back to "Lịch sử tiêm" ("Vaccination history") and says "Đã lưu mũi tiêm." ("The dose was saved.") "Xoá mũi tiêm" ("Delete dose") on the edit form asks "Xoá mũi tiêm này?" ("Delete this dose?") and says "Sau khi xoá không khôi phục được." ("It cannot be restored once deleted."), with the buttons "Xoá mũi tiêm" ("Delete dose") and "Huỷ" ("Cancel"), which work as in F01.4. Afterwards: "Đã xoá mũi tiêm." ("The dose was deleted.") Storage failures are told as in F01.2.
- **Double taps and several tabs.** A double tap on "Lưu" ("Save") stores one dose, its second tap changes nothing on the page that follows, and the form for the next dose is empty. Every form with "Lưu" ignores a second submit while the first is still saving, also from the keyboard: otherwise the second save of a dose would find it stored, see no new line and replace the warnings with "Đã lưu mũi tiêm." ("The dose was saved.") The second tap of a double tap on "Sửa" ("Edit") or "Thêm mũi tiêm" ("Add a dose") changes nothing in the form that opens. Two tabs that add a dose to one profile keep both. A dose or a profile deleted in another tab does not come back when a form still open for it is saved: the form stays and says which is gone, "Chưa lưu được vì mũi tiêm này đã bị xoá." ("Not saved, because this dose was deleted.") or "Chưa lưu được vì hồ sơ này đã bị xoá." ("Not saved, because this profile was deleted.")

**F04.5 "Tôi không nhớ lịch sử tiêm thời nhỏ" ("I don't remember my childhood vaccination history")**
- One tap when creating a profile (or in profile settings): the milestones of every series with the attribute **stage = childhood** (a series attribute, entered by the admin) whose due date is **before the moment the option was chosen** are treated as "chưa rõ" ("unknown"). Later milestones are calculated normally — the same cut-off as option 1 of F03.6 (so a young child's future milestones are not stuck in ⚪). As with option 1, the profile must carry the time the option was chosen, read the same way (F03.6, F05.1). A milestone whose dates were checked against a childhood-stage series as a later version (F05.1) is a childhood milestone.
- This flag is only a **default**: for any disease that already has dose records or its own disease declaration, that specific data takes precedence (F04.6): option 2 does not apply at all to such a disease, nor to series of the adult stage. Diseases that are certainly out of age go to the "Không còn trong độ tuổi tiêm" ("No longer within the vaccination age") block instead (F05.11).
- These items are grouped into **one "Nên hỏi bác sĩ hoặc xét nghiệm" ("Ask a doctor or get tested") bucket** (e.g. hepatitis B antibody test), and are not shown as individual red "quá hạn" ("overdue") items.
- Recommendations prioritize what can be done right away at the current age (annual flu, tetanus–diphtheria booster, HPV if within the age range, shingles / pneumococcal by age, MMR & varicella before pregnancy…).

**F04.6 Per-disease records (after asking a doctor)**

Disease declarations come in **two kinds**, with different precedence:
- **History declarations** — "chưa rõ" ("unknown", F04.2 level 5) and "đã xác nhận chưa tiêm" ("confirmed not vaccinated", F03.6 quick button). They describe the vaccination history: dose records for the disease take precedence over them, and they take precedence over the profile's history status (F03.6, F04.5).
- **Acknowledged declarations** — the four records in the table below. While active they **win even when dose records exist** and move the disease to the "Đã ghi nhận" ("Recorded") block (F05.11 layer 2).

| Record | Effect |
|---|---|
| "Đã có miễn dịch (xét nghiệm / đã mắc)" ("Already immune (test / had the disease)") | Moves to the "Đã ghi nhận" ("Recorded") block; **cannot be chosen** for diseases with a periodic booster rule (tetanus, flu…), whatever the rule's validity window, even when dose records exist |
| "Bác sĩ khuyên không tiêm" ("Doctor advised not to vaccinate") | Moves to the "Đã ghi nhận" ("Recorded") block |
| "Hoãn đến [ngày]" ("Postpone until [date]") | Moves to the "Đã ghi nhận" ("Recorded") block. The selected date must be after today. On that date the record expires and the item **automatically returns** to the bucket the engine computes, with an in-app banner (F08.1) |
| "Tôi chọn không tiêm lúc này" ("I choose not to get vaccinated at this time") | Moves to the "Đã ghi nhận" ("Recorded") block; **asks again after 12 months** (through the notification center). It stays in the block until the user answers the re-ask; it does not return automatically |
- Recorded items do not send emails and do not count toward the attention level.
- A record can be cancelled at any time → the item returns to the bucket assigned by the recommendation engine.
- Each profile stores one declaration per disease (DiseaseDeclaration, §5). The server records the creation time and returns its Vietnam calendar day. Replacing the declaration with the same kind keeps that time and the level-5 cut-off. Changing the kind records a new time. For a guest the device writes that day, the day in Vietnam, by the same rules.
- The quick buttons (F03.6) store "Chưa tiêm mũi nào" ("Not vaccinated with any dose yet") and "Không nhớ đã tiêm hay chưa" ("Does not remember whether vaccinated") for an adult, by the same rules and one more: the question must still stand.
- Until F08.1 exists nobody is reminded or asked again: not on the date of a postponement, and not 12 months after "Tôi chọn không tiêm lúc này" ("I choose not to get vaccinated at this time"). The form says so.

**The page for one disease.** A guest records each of the six kinds of declaration on a page of its own, at `/ho-so/:id/benh/:disease`, reached by the link on the item (F05.14). It needs no disclaimer tick, as the pages for profiles and doses (F02.2). Only once the disclaimer is accepted does it start the engine, for its save (F05.14). From top to bottom:
1. The title "Ghi nhận về một bệnh" ("A record about one disease"), and under it the profile's nickname and the name of the disease.
2. "Nếu có mũi đã tiêm mà chưa nhập, hãy thêm mũi tiêm." ("If a dose was given but not entered, add it.") with the link "Thêm mũi tiêm" ("Add a dose").
3. One group of radio buttons, each with its line below it, and "Lưu" ("Save") and "Huỷ" ("Cancel").

| Choice | Line below it |
|---|---|
| "Chưa tiêm mũi nào" ("Not vaccinated with any dose yet") | "Gợi ý tính như chưa tiêm mũi nào phòng bệnh này, nên có thể hiện là quá hạn." ("The suggestion is worked out as if no dose against this disease was given, so it can show as overdue.") |
| "Không nhớ đã tiêm hay chưa" ("Does not remember whether vaccinated") | "Mũi đến hạn trước khi ghi nhận không còn hiện là quá hạn, và các mũi sau có thể không hiện. Hãy hỏi bác sĩ, hoặc thêm mũi tiêm khi tìm được sổ tiêm." ("A dose that was due before the record no longer shows as overdue, and later doses may not show. Ask a doctor, or add the dose when you find the vaccination record.") |
| "Đã có miễn dịch (xét nghiệm / đã mắc)" ("Already immune (test / had the disease)") | "Bệnh này không còn hiện là đến hạn hay quá hạn, cho đến khi bạn xoá ghi nhận." ("This disease no longer shows as due or overdue until you delete the record.") |
| "Bác sĩ khuyên không tiêm" ("Doctor advised not to vaccinate") | the same |
| "Hoãn đến một ngày" ("Postpone until a date") | "Bệnh này không còn hiện là đến hạn hay quá hạn cho đến ngày đó. Khi đó VaxBook tính lại nhưng không nhắc bạn, và có thể đã quá độ tuổi tiêm. Hãy hỏi bác sĩ trước khi hoãn." ("This disease no longer shows as due or overdue until that date. VaxBook then works it out again but does not remind you, and the vaccination age may have passed. Ask a doctor before postponing.") |
| "Tôi chọn không tiêm lúc này" ("I choose not to get vaccinated at this time") | the same as for immune, then "VaxBook không hỏi lại. Một số vaccine có giới hạn tuổi tiêm, nên hãy hỏi bác sĩ." ("VaxBook does not ask again. Some vaccines have an age limit, so ask a doctor.") |
| "Xoá ghi nhận này" ("Delete this record"), only with a stored record | "Gợi ý cho bệnh này tính như khi chưa ghi nhận gì, nên có thể hiện là quá hạn." ("The suggestion for this disease is as if nothing had been recorded, so it can show as overdue.") |

- The stored record is chosen at first; without one, nothing is. With "Hoãn đến một ngày" the form has "Hoãn đến ngày" ("Postpone until") as boxes for day, month and year, right below that choice.
- **Which choices a disease has** follows from the rule set and the profile, and the link (F05.14) and the form follow the same rule:
  - An information-only disease (`scheduling` is `infoOnly` or `pregnancyInfoOnly`) has none. The engine never uses a record on the first kind, and on the second only during a pregnancy.
  - A disease with a periodic booster rule, whatever its validity window, has no "Đã có miễn dịch".
  - A disease with a dose record has no "Chưa tiêm mũi nào" and no "Không nhớ đã tiêm hay chưa". Neither has an effect of its own beside a dose, but each still switches off the "Chưa nhập" ("Not entered") of F03.6 for that disease, so a dose that is not entered yet could show as overdue. The account API still accepts them; the web app only does not offer them.
- A stored record is always shown and can always be deleted: also one that is no longer offered, one of a disease that the rule set lacks, and without the list of diseases. A stored record that is not offered is a choice too, without its line. "Xoá ghi nhận này" has no line on a disease that offers nothing.
- **One record per disease.** Saving replaces the stored one, and the form says so beforehand. The profile keeps no trace of the old one, so after an expiry or a deletion the app says that the advice is as if nothing had been recorded. That is true whether there was an earlier record or not.
- **The day of the record** is `createdAt`. The same kind keeps its day, also when only the date of the postponement changes, and another kind takes today in Vietnam. To give "Không nhớ" a new day, delete it and record it again.
- **The date of a postponement** is after today in Vietnam, and at the latest in 2199, the last year the engine takes. There is no other limit, as on the server. The status line and the item name the date, so a wrong year can be seen. A date that is not shown is neither saved nor checked. A refused save keeps what was typed, says in text what to do and moves focus to the first wrong box.
- **After "Lưu" ("Save") or "Huỷ" ("Cancel")** the app goes to the profile's recommendations (F05.14).
- **The automatic exit.** Saving "Không nhớ đã tiêm hay chưa" ("Does not remember whether vaccinated") or "Chưa tiêm mũi nào" ("Not vaccinated with any dose yet") can take the profile out of "Chưa nhập xong" ("Not finished entering"), and the status line then says so (F03.6). Saving one of the four acknowledged records, and "Xoá ghi nhận này" ("Delete this record"), never do.
- **Without the list of diseases** the page says so as the dose form does (F04.1), with "Thử lại" ("Try again"). Until the list is there, only a stored record and "Xoá ghi nhận này" can be chosen, and the date of a stored postponement can be changed; with no stored record there are no choices and no "Lưu". A postponement and "Xoá ghi nhận này" have their lines there too. Another stored record has none, because what it does depends on the disease.
- **Nothing to show:** once the list is there, an address with an unknown or information-only disease and no stored record gives the not-found page.
- The list comes from the current rule set, as the names on the dose form do. The page's copy can be older than the engine's. The worst case for the advice is an "Đã có miễn dịch" that the engine ignores, and the item then says so (F05.13). A disease that only the newer rule set schedules gives the not-found page until the user reloads.
- **Several tabs.** Saving or deleting a record changes only the record of its disease and keeps the doses and the pregnancy, and saving those keeps the record. Two tabs that record different diseases keep both; for the same disease the last save counts, as for the pregnancy status. A new "Không nhớ" or "Chưa tiêm mũi nào" is refused when the disease has a dose by the time of the save; saving again the kind that is stored is not. The server has no such check, so this is a rule of the web app. Deleting a record that is gone is no error. A deleted profile does not come back. A double tap on the link or on "Lưu" changes nothing beyond the one save.

| When | Text |
|---|---|
| a record is stored, above the choices | "Mỗi bệnh chỉ có một ghi nhận. Ghi nhận mới thay thế ghi nhận cũ. Khi ghi nhận mới hết hạn hoặc bị xoá, ghi nhận cũ không trở lại." ("Each disease has only one record. A new record replaces the old one. When the new one ends or is deleted, the old one does not come back.") |
| the disease has a booster rule | "Bệnh này có thể cần mũi nhắc lại, nên không ghi được “Đã có miễn dịch”." ("This disease may need boosters, so “Already immune” cannot be recorded.") True also for a rule that has ended or not started |
| the disease has a dose record | "Bệnh này đã có mũi tiêm trong “Lịch sử tiêm”, nên không ghi được “Chưa tiêm mũi nào” và “Không nhớ đã tiêm hay chưa”." ("This disease has doses in “Vaccination history”, so these two cannot be recorded.") |
| the disease is information-only, with a stored record | "VaxBook không tính lịch cho bệnh này, nên không ghi thêm được gì." ("VaxBook does not work out a schedule for this disease, so nothing more can be recorded.") It does not say that the record is unused: during a pregnancy the engine uses one on a `pregnancyInfoOnly` disease |
| the rule set lacks the disease, with a stored record | "Không còn trong danh mục" ("No longer in the catalog") as the name, then "Ghi nhận này không được dùng cho gợi ý nào." ("No suggestion uses this record.") |
| nothing chosen | "Hãy chọn một mục." ("Choose one.") |
| the date is empty or half filled | "Hãy nhập đủ ngày, tháng, năm." ("Enter the full day, month and year.") |
| the date does not exist; the year does not have 4 digits, or is before 1900 | as on the pregnancy page (F05.7): "Ngày này không có thật. Hãy kiểm tra lại." ("This date does not exist. Check it."); "Năm cần đủ 4 chữ số, từ 1900 trở đi." ("The year needs 4 digits, from 1900 on.") |
| the date is today or earlier, or after 2199 | "Ngày hoãn phải sau hôm nay và trước năm 2200." ("The date must be after today and before the year 2200.") |
| saved | "Đã lưu ghi nhận về Sởi." ("The record about Measles was saved."); a postponement: "Đã lưu ghi nhận về Sởi: hoãn đến 01/03/2027." ("The record about Measles was saved: postponed until 01/03/2027.") |
| the same, for an acknowledged record that the disease offers | then "Bệnh này nằm trong nhóm “Đã ghi nhận” ở phần cuối trang gợi ý." ("This disease is in the group “Recorded” in the last part of the suggestions page.") |
| a new history record, but another tab has added a dose | "Chưa lưu được vì bệnh này đã có mũi tiêm trong “Lịch sử tiêm”." ("Not saved, because this disease has doses in “Vaccination history”.") |
| deleted | "Đã xoá ghi nhận về Sởi. Gợi ý cho bệnh này tính như khi chưa ghi nhận gì." ("The record about Measles was deleted. The suggestion for this disease is as if nothing had been recorded.") For a disease with no choices only the first sentence |
| saved or deleted without a name, because the list or the disease is missing | "Đã lưu ghi nhận." ("The record was saved."), "Đã xoá ghi nhận." ("The record was deleted.") |
| the profile was deleted, storage failed | the texts that the pregnancy form has (F01.2, F01.4) |

### F05 — Recommendation engine

**F05.1 Inputs**
Age (from the date of birth, with its corresponding precision), sex, vaccination history (with precision), products used, the profile's disease declarations, the pregnant / planning a pregnancy flags, the profile's history status and the time it was chosen (F03.6), and the currently published **rule set version**.
- The **next dose** is computed with the rules and TCMR labels **in effect on the calculation date** (today). A series or rule is in effect from its start date up to, but not including, its end date. When a later version of the disease's series starts on or before the next dose's overdue date, the dates shown must also meet that version on every day it is in effect: the earliest allowed date is the first day from which every day up to the overdue date meets the minimums of the series in effect that day, and only the products that the later version also offers are listed. When the later version disagrees with today's next dose, the merged dates pass a maximum age, no product is offered by both, or only the later version offers a product → ⚪ "Khuyến cáo sắp thay đổi — hỏi bác sĩ" ("The recommendation is about to change — ask a doctor") (reason `RULE_CHANGE_PENDING`). A periodic booster is checked the same way: each later version of the disease's rules that starts on or before the booster's overdue date must give the same dose number and dates, otherwise → the same ⚪ `RULE_CHANGE_PENDING` (F05.12). A later version, starting on or before the next dose's overdue date, whose allowed additional dose rules sort the doses into additional, possibly additional and counted doses differently from today's rules also gives this ⚪ (F05.2). A recorded dose is checked against the rule in effect on its dose date **or** the rule in effect today (F05.10); an allowed additional dose or same-product rule likewise applies to a dose when it is in effect on the dose's date or today (F05.2).
- A scheduled disease with **no series in effect** on the calculation date → ⚪ `NO_SERIES_IN_EFFECT`; it is never silently dropped, even when its doses completed a series that has since ended.
- **Input validation** is a separate step from the calculation; the server and the guest data import run it before calculating. The engine never coerces values: an unparseable dose date gives ⚪ `INVALID_DATE` for the diseases of that record, and so, each with its own reason, does a dose date that is out of range (`OUT_OF_RANGE`), after today (`DATE_IN_FUTURE`) or before the date of birth (`DATE_BEFORE_BIRTH`), a level-4 dose date that has a value (`UNEXPECTED_VALUE`), or a product the rule set version does not have (`UNKNOWN_PRODUCT`). A month- or year-precision date is after today or before birth only when its whole period is. This ⚪ is a data ⚪ (F05.11 layer 7), so layers 1–5 still win over it; saving such a record stays blocked (F04.4), but stored data can reach this state (an edited date of birth, a device clock, a guest import) and it must not blank the profile. An invalid date of birth, or a "Chưa nhập xong" ("Not finished entering") or "Không nhớ lịch sử thời nhỏ" ("I don't remember my childhood history") history status without the time it was chosen, is an input error and no assessment is produced.

**F05.2 Rule types to support** (derived from the VNVC vaccination booklet and research)
| Type | Example |
|---|---|
| Standard series by age milestone | Newborn hepatitis B within 24h; 6in1 at 2-3-4 months |
| **Alternative series** for the same disease (alternative plans within one series; every plan must have the same number of doses) | 2-3-4 months or 2-4-6 months (cells marked `*` in the booklet) |
| **Series by product × starting age** (start age is required whenever a (disease, product) pair has more than one series) | Rotarix 2 doses / RotaTeq 3 doses; Gardasil 9: 9–14 years 2 doses, 15–45 years 3 doses |
| Minimum age / maximum age to start / maximum age to complete | Rota must be completed before 24 or 32 weeks depending on the product; Hib not needed after 5 years |
| Minimum interval between doses (from the previous dose, and optionally from the first dose) | MMR 2 doses ≥ 1 month apart |
| **Catch-up** ("if not yet vaccinated") by age | Hepatitis A 2 doses if not yet vaccinated. A series may set an optional **catch-up age** (`catchUpAfterAge`): when F (F05.4b: the later of today and the earliest allowed date of the next dose) is at or after that age → ⚪ `CATCH_UP_ASK_DOCTOR` "Lịch tiêm bù — hỏi bác sĩ" ("Catch-up schedule — ask a doctor"; weaker words with an imprecise date of birth, F05.5) instead of any scheduled next dose (🔴, 🟠, 🟡, ✅ "Đang theo phác đồ" ("On series") or "Chưa tới lịch tiêm" ("Not yet scheduled")). Across a later version of the rules (F05.1), F uses the merged earliest date, and an item never shows both `CATCH_UP_ASK_DOCTOR` and `RULE_CHANGE_PENDING`. With an imprecise date of birth, a next dose that is past the catch-up age only for some possible dates of birth → ⚪ "Nhập ngày sinh đầy đủ" ("Enter the full date of birth"). Dose counts that shrink with the age at the current dose are not modelled in the MVP |
| **Periodic booster** | Influenza every year; tetanus 5–10 years; Japanese encephalitis, typhoid 3 years. Each rule states whether the booster interval is counted as "months from the previous dose" or "by season", and the behavior when the last dose is unknown — at level 4, or the series is ⚪ because of the history with no dated dose ("treat as due" or "⚪ ask a doctor"); admin enters it with a source; without a source the default is ⚪. Calculation: F05.12 |
| **Allowed additional dose** | A monovalent newborn hepatitis B dose does not change the 6in1 series. A dose is set aside as additional only when it is **certainly** given before the rule's age limit, for every possible date of birth and dose date. The rule applies to a dose when it is in effect on the dose's date or today, so a rule that has ended still sets aside the doses given while it was in effect; an undated dose is judged by a rule in effect on some day on or before today and, when the date of birth is known, on or after the earliest possible date of birth. A dose that may or may not be additional (undated, no date of birth, a date range that straddles the limit, or a date range that lies only partly within the dates of a rule that is not in effect today; a dose whose product is unknown for the disease is never certainly additional, so it is possibly additional when it may fall before the limit, and counted as usual when it is certainly dated after it) is evaluated both counted and set aside: if the two differ in completeness, next dose number, out of age, bucket, block or the next dose's dates → ⚪ "{mũi}: bổ sung ngày tiêm, tên vaccine của mũi này hoặc ngày sinh để tính lịch" ("{dose}: add this dose's date or vaccine name, or the date of birth, to work out the schedule") (reason `DOSE_POSSIBLY_EXTRA`); otherwise the counted result is shown. One string covers every case: the dose's date, its vaccine name or the date of birth settles it, and the client needs no case logic |
| **Same-product requirement** (disease-level rule, with citation) | Rota: should be completed with the same product (F04.3). The rule applies when it is in effect today or on a possible date of a dose of a known product |
| **Before pregnancy** | MMR, varicella should be given at least 3 months before pregnancy |
| **Information-only** (not scheduled; a property of the disease, not a rule) | Rabies (by exposure / risk), cholera |

- Series in progress: **continue, do not restart** (per WHO Table 3 — see the research document).
- Parameters such as tolerance, overdue buffer… are **rule fields**; admin enters them with a source; without a source the default is 0.
- **Display constants** — the 7-day overdue grace (F05.4), the 30-day and 6-month bucket thresholds (F05.4), the 3-month "sau sinh" ("after delivery") note and the 3-month look-back of `LIVE_VACCINE_BEFORE_PREGNANCY` with the 10 months before the estimated delivery date it counts from (F05.7), and the adult age of 18 years for the quick button and for a booster after an unknown history (F03.6, F05.12) — are constants of the engine, not medical rules; the citation requirement of P2 does not apply to them.
- **Rule set validation** (checked on every changeset): every alternative plan within one series has the same number of doses — plans with different dose counts can only be entered as separate series that differ by product or by non-overlapping start age; otherwise the admin chooses one plan (with citation) or the disease is not scheduled. Start age is present whenever a (disease, product) pair has more than one series; the start-age checks apply only between series whose validity windows overlap. A series whose start-age bracket is above another bracket of its (disease, product) pair is rejected when the minimum age of its first dose, in any plan, may be later than its start age, whatever the validity windows, or than the upper bound of a bracket below it whose validity window overlaps its own, unless one bracket below it whose upper bound is certainly at or after that minimum age is in effect on every day the two windows share (`FIRST_DOSE_MIN_AGE_ABOVE_REACH`), so a first dose given on a shown date is never too young for the bracket that judges it. A series whose maximum age is certainly not after its minimum age can never start and is rejected; when that holds only for some month lengths, a warning is shown. A disease has at most one periodic booster rule, and at most one before-pregnancy rule, in effect on any day. A booster rule must not be in effect on a day its primary series is not (rejected, `AFTER_SERIES_NOT_IN_EFFECT`). An additional-dose rule is rejected when a series in effect on a day the rule is can show one of the rule's products for a dose at an age at which the rule may still set that dose aside (`EXTRA_DOSE_PRODUCT_OFFERED_BEFORE_MAX_AGE`), so a dose of a shown product given on a shown date on which the rule is in effect is never set aside. A series or rule on an information-only disease, or on one that is information-only during pregnancy, is rejected; "considered during pregnancy" is rejected on a disease that is information-only during pregnancy, and allowed on an information-only one. Warnings (authoring hints): a booster, additional-dose or same-product rule with an end date (`RULE_VALIDITY_BOUNDED`; a successor that gives other booster dates makes each booster whose overdue date reaches the end date ⚪ until that date, F05.12), a start-age bracket whose dose-1 due or overdue date can fall in the bracket above while that bracket has its own maximum age (`DUE_PAST_BRACKET_MAX`; the engine caps such a date at the bracket above's limit when that limit would reject it, F05.4b), and a before-pregnancy rule for a disease with no live product (`PRE_PREGNANCY_NO_LIVE_PRODUCT`). A warning is shown when a changeset ends the last series of a scheduled disease. The admin sees these problems with the messages of F11.4.

**F05.3 Recommendation by disease or by product (hybrid)**
- Series are computed **per disease**; each combination vaccine dose counts as one dose for each disease it protects against. Product X's series only determines X's own attributes (number of doses, intervals, maximum age).
- No dose given yet → recommend by **disease**, listing the age-appropriate products (for a pregnant profile, without live vaccines — F05.7); the series of retired products are used only when no other series is left. When the date of birth is a range, each end uses the start-age bracket valid at that end (F05.5).
- First dose given with product X → later doses are computed from **X's series attributes**.
- **"Safest series"** — applies when the doses of one disease used different products, or a dose has an unknown product / a product outside the catalog (an implied dose counts as a dose of unknown product, and so does a dose whose product does not list the disease). The **possible products** are the catalog products, including retired (soft-deleted) ones, which stay in the rule set version with their series and are treated as unknown products (F11.3). Take each dimension across the candidate series: number of doses = **largest**; minimum interval = **longest**; minimum age = **latest**; maximum age = the **smallest L** (maximum age to complete − 1 day, at the older end of the birth-date range) among the candidates that still need the dose, from which the last allowed day is derived (F05.4b).
- **Maximum ages that disagree**: if the candidates have different maximum ages that lead to different conclusions → ⚪ Chưa rõ ("Unclear"); do not report over-age (P1). The reason depends on the doses' products:
  - some dose has an unknown product (a catalog product that does not list the disease included) → `CHECK_PRODUCT_NAME` "Kiểm tra tên vaccine trong sổ tiêm" ("Check the vaccine name in the vaccination record");
  - every dose has a named product (catalog, retired, or a named free-text product) → `MIXED_PRODUCTS` "Chưa rõ áp dụng lịch của loại vaccine nào cho các mũi đã tiêm — hỏi bác sĩ" ("It is unclear which vaccine's schedule applies to the doses given — ask a doctor"). A single retired or named free-text product is enough, so the text does not say that several types were used.
- **Off-catalog product**: when the series is complete per the safest series over the catalog products → ✅ with the estimated label and "Chưa đối chiếu được tên vaccine đã nhập với danh mục — hỏi bác sĩ đã đủ mũi chưa" ("The entered vaccine name could not be matched with the catalog — ask a doctor whether the series is complete") (reason `PRODUCT_NOT_IN_CATALOG`).
- **Merge order** of dates: (1) within each candidate series, collapse the alternative plans (F05.4); (2) across candidate series, the earliest allowed date, the due date and the overdue date each take their **latest** value, and across a later version of the rules the earliest allowed date follows F05.1; (3) then apply the maximum-age cap (F05.4b). The note "Có nhiều lịch tiêm cho mũi này — hỏi bác sĩ" ("There is more than one schedule for this dose — ask a doctor") (`ALTERNATIVE_PLANS`) is given once for each candidate series at the next dose number that still has two or more alternative plans (F05.4b); for a pregnant profile, not for a series whose product is live (F05.7).
- The safest-series explanation reads "Mỗi loại vaccine có thể có lịch riêng. VaxBook tính theo hướng an toàn nhất: nhiều mũi nhất, khoảng cách dài nhất. Đã so các lịch: A, B, lịch chung" ("Each vaccine may have its own schedule. VaxBook takes the safest: the most doses and the longest intervals. Schedules compared: A, B, the general schedule"). A and B are the products of the candidate series, and a series with no product is "lịch chung" ("general schedule"). Each name shows once; with fewer than two different names the last sentence is left out.

**F05.4 Result buckets**

Date definitions for each next dose:
- **Earliest allowed date** = the date that satisfies the minimum age and the minimum intervals.
- **Due date** = max(earliest allowed date, recommended milestone), then capped at the last allowed day when the dose can still be given by then, i.e. max(today, earliest allowed date) is not after it (F05.4b).
- **Overdue date** = due date + **max(buffer, 7 days)**; buffer is a rule field (default 0). The 7 days is a display constant of the engine (F05.2), matching the "Bạn đã tiêm chưa?" ("Have you been vaccinated yet?") email on day 7 after the due date (F08); a sourced buffer longer than 7 days still wins. A dose capped by the maximum age has its overdue date capped too (F05.4b). Seasonal boosters use the end of the season window instead (F05.12).

| Bucket | Condition |
|---|---|
| 🔴 Quá hạn / cần tiêm bù ("Overdue / catch-up needed") | Today ≥ overdue date **and it is certain** the person is still within the eligible age. **Never** for a dose capped by the maximum age (F05.4b), a seasonal booster, or a booster shown as due after an unknown last dose (F05.12) |
| 🟠 Đến hạn ("Due") | Today ≥ earliest allowed date, due date ≤ today + 30 days, and today < overdue date. So on the due date itself the dose is 🟠, and from due date + 7 days (with buffer ≤ 7) it is 🔴. A dose capped by the maximum age stays 🟠 until its last allowed day, with "Hạn chót DD/MM/YYYY" ("Last day DD/MM/YYYY") (F05.4b) |
| 🟡 Sắp tới ("Upcoming") | Due date in (today + 30 days, today + 6 months], **or** today < earliest allowed date and due date ≤ today + 30 days |
| ⚪ Chưa rõ ("Unclear") | Not enough data to conclude, for example: the birth-date range gives results that differ in a way that matters (F05.5); the candidate products disagree (F05.3); a dose may be invalid, unless the out-of-age block wins (F05.10); the latest dose is level 4 and the disease is not certainly out of age (F04.2); no date of birth where an age limit matters (F05.5). Which reason shows, and which states it masks, follows F05.11. Has a sub-group "Nên hỏi bác sĩ hoặc xét nghiệm" ("Ask a doctor or get tested") |
| ✅ Đã hoàn thành ("Completed") | Series complete (and the booster period not yet reached), including a series complete per the catalog products while a dose has an off-catalog product (estimated label, F05.3). A series in progress with **at least one dose given** whose next dose is **more than 6 months** away also goes here, with the label "Đang theo phác đồ — mũi tiếp dự kiến MM/YYYY" ("On series — next dose expected MM/YYYY"). A finished series whose booster is more than 6 months away is here too, with "Mũi nhắc lại dự kiến MM/YYYY" ("Booster expected MM/YYYY"): "Đang theo phác đồ" is only for a series in progress |

With **no dose given yet** and the due date of dose 1 more than 6 months after today, the dose goes to the "Chưa tới lịch tiêm" ("Not yet scheduled") block (F05.4a), not to ✅; it moves to 🟡 and then 🟠 as time passes.

Each next dose belongs to **exactly one** bucket in the table above or one block in F05.4a; when several apply, the precedence in F05.11 decides.

**F05.4a Blocks outside the 5 buckets** (collapsed, but open when an item in it has a live-vaccine note (F05.7); at the bottom of the page, **not highlighted in red**, no email, not counted toward the attention level)
| Block | Content |
|---|---|
| Chưa tới lịch tiêm ("Not yet scheduled") | No dose given yet and the due date of dose 1 is **more than 6 months** after today. Item label: "Chưa tới tuổi tiêm — dự kiến MM/YYYY" ("Not yet of vaccination age — expected MM/YYYY") when today < earliest allowed date; otherwise "Theo lịch khuyến cáo — dự kiến MM/YYYY, hiện đã có thể tiêm" ("Per the recommended schedule — expected MM/YYYY, may already be given now"). Pregnant profile: see F05.7 |
| Không còn trong độ tuổi tiêm — hỏi bác sĩ ("No longer within the vaccination age — ask a doctor") | Past the maximum age to start, or an incomplete series past the maximum age to complete, **or the next dose can no longer be given before the maximum age** (max(today, earliest allowed date) is after the last allowed day, F05.4b) (e.g. Rota for a 7-month-old baby; Hib after 5 years) — only when **certainly** over age, i.e. at the young end of the birth-date range and from the earliest possible dates of the doses given (P1, F05.4b). With no dose record other than those set aside as certainly extra (SAD §5.3 step 2), the block means that no series of the disease, a retired product's included, covers the age, or that the series that cover it can no longer be started and no later start-age bracket of their product group can still take a first dose. |
| Chỉ lưu trữ — không nhắc lịch ("Record only — no reminders") | Every information-only / non-scheduled disease (e.g. rabies), with or without a recorded dose, so that every disease shows exactly once |
| Đã ghi nhận ("Recorded") | Items with an active acknowledged declaration (F04.6). See below for what such an item says |
| Hoãn trong thai kỳ / Trong thai kỳ ("Postponed during pregnancy" / "During pregnancy") | See F05.7 |

**What hides something urgent says so** in "Đã ghi nhận" ("Recorded"), and the block stays collapsed: only a live-vaccine note opens it. With "Hoãn đến một ngày" ("Postpone until a date") or "Tôi chọn không tiêm lúc này" ("I choose not to get vaccinated at this time"), an item says that the age may have passed when `OUT_OF_AGE` is among its reasons. Otherwise it says that there is an age limit when any series of the disease in the rule set has `maxAgeStart`, `maxAgeComplete` or a `startAge` with `max`: that is a fact of the rule set and copies no engine rule. A `startAge` with `max` does not count when a series of the same product that is in effect today has no such end: a later start only means other doses. With `COMPLETE` there is no such line, because no dose is left to be late for. An item with `PRE_PREGNANCY` also shows how long before a pregnancy the doses should be finished, because a postponement can run past that time. With any of the four acknowledged records, an item with `IN_PREGNANCY` also shows the sentence for a pregnancy, so a record made years before does not hide it. The texts are in F05.13.

The **age-based** "Không còn trong độ tuổi tiêm" ("No longer within the vaccination age") states — past the maximum age to start or to complete — are mapped to the **"Không khuyến cáo"** ("Not recommended") cell in the age schedule table (F06), so the table and the recommendations do not diverge. A state that also depends on the profile's own dose dates (the next dose no longer fits before the maximum age) has no equivalent in the table, which does not know the history.

**Alternative series** (alternative plans within one series, e.g. 2-3-4 or 2-4-6 months; all plans have the same number of doses, F05.2): each plan is computed separately. The due date — and the earliest allowed date from that same plan — follow the plan that gives the **earliest due date**; the overdue date follows the **latest** plan. Across candidate series and the maximum-age cap: merge order in F05.3. The card says "Có nhiều lịch tiêm cho mũi này — hỏi bác sĩ" ("There is more than one schedule for this dose — ask a doctor") and names no months: the reason gives only the series, and a plan that a maximum age has ruled out must not be named (P1). Do not infer the alternative plan from the intervals already given. A recorded dose is valid if it satisfies the dose rule of at least one plan (F05.10).

Each recommendation shows:
- The label **TCMR (miễn phí tại trạm y tế)** ("TCMR (free at commune health stations)") or **Dịch vụ (có phí)** ("Paid service") for **each listed product** (see F07). For TCMR vaccines that are being rolled out gradually (Rota, pneumococcal, HPV): show *"TCMR — có thể chưa triển khai tại địa phương, hỏi trạm y tế"* ("TCMR — may not yet be available locally, ask the commune health station"). Do not ask for the user's province / city.
- Citation + rule set update date.
- Standard disclaimer line (F10.1 tier 2).
- The label "⚠️ dựa trên thông tin ước lượng" ("⚠️ based on estimated information") when applicable.
- The last allowed day "Hạn chót DD/MM/YYYY" ("Last day DD/MM/YYYY"), with its year because it can fall in the next one, when the due date is capped (F05.4b).

While the rule set has no source, no update date and no TCMR label in the contract, which is so today, the recommendations page shows none of the three and invents none. The standard line then reads "Tham khảo · Hỏi bác sĩ trước khi tiêm" ("For reference · Ask a doctor before vaccination") and is on every item, in every group. No real rule set is served before its sources, its update date and its TCMR labels are in the contract and on the page (P2, F10.1). The only rule set served today is an illustrative one, in development, and the page says so (F05.14).

**F05.4b Maximum-age cap (last allowed day)**

For a series with a maximum age to complete, the engine computes a **last allowed day** ("hạn chót") per next dose so that, whenever the earliest allowed date allows it, the due date never falls after the last day the dose can still be given and the series completed in time:
- **L** = maximum age to complete − 1 day, computed at the **older end** of the whole birth-date range (P1), for every date the engine evaluates; whether a conclusion is certain uses each date's own limits. Maximum ages are exclusive: the last allowed day is birth + maximum age − 1 day. For dose 1, L in the table below means the earlier of L and the day before the maximum age to start or the last start-age bracket's upper bound (read at the older end of the start-age sub-range): past it, dose 1 can no longer be given. For dose 1, L also stays within the maximum ages to start and to complete of the start-age brackets above the chosen one, in the same product's series, each from the age at which that bracket starts, because a dose 1 given at those ages is judged by that bracket (F05.5); a bracket whose ages end, for every possible date of birth, by the first day dose 1 may be given (F) is skipped, and a bracket above with no maximum age of its own adds no limit.
- **L_k** (last allowed day of dose k) = the latest day for dose k from which the remaining doses, each given on its earliest allowed date under its most lenient plan (with the minimum interval from the first dose, later minimum ages and the month-end rule), still end before the maximum age to complete — the last day dose k can be given and still leave room to complete the series. With no dose given yet, also take the minimum with (maximum age to start − 1 day); the upper bound of the last start-age bracket of the product's series also limits dose 1, read at the older end of the start-age sub-range (F05.5). For dose 1, L_k also stays within the brackets above, as for L, each read with its own maximum age to start and the last day for dose 1 that still leaves room to complete its own series.
- With several candidate series (unknown product, mixed products, off-catalog product), use the **smallest L** among the candidates that still need dose k; with no dose given, only among the candidates whose product is still listed or that list no product, so a listed product is never capped by the series of a product the item no longer offers (also across a later version of the rules, F05.1). The cap is applied **after** the merge of F05.3. Each candidate is out of age or not by its own limits; a plan whose F is past its own limit is dropped before the plan choice, and a candidate is out of age only when every plan is dropped. The item is out of age only when every candidate that still needs a dose is certainly out and none is complete.

Then, for the next dose k, with **F** = max(today, earliest allowed date) (the first day from today on which the dose may be given):
| Case | Result |
|---|---|
| F ≤ L_k | Due date and overdue date = min(current value, L_k), whatever the source of the buffer. If this lowers either date, the dose is **capped**: reason `DUE_CAPPED_BY_MAX_AGE`, **never 🔴**, shown 🟠 until L_k with "Hạn chót DD/MM/YYYY" ("Last day DD/MM/YYYY"); the reminder emails before the due date (7 days, 1 day) use the capped due date (F08). Otherwise the dates are unchanged and the bucket follows F05.4 |
| L_k < F ≤ L | Due date and overdue date are capped at L, the last day the dose can still be given, and the dose is **never 🔴**: 🟠 until L, with "Có thể không kịp đủ phác đồ — hỏi bác sĩ sớm. Mũi này chỉ còn tiêm được đến hết ngày DD/MM/YYYY" ("May not be able to complete the series — ask a doctor soon. This dose can only be given until DD/MM/YYYY"), not called "Hạn chót", which is the last day that still leaves room to finish the series (reason `SERIES_MAY_NOT_COMPLETE` with that last day; informational: doses are still given up to the maximum age). The app may show the chain of remaining doses computed from F, at the young end of the birth-date range; the engine does not compute it |
| F > L | "Không còn trong độ tuổi tiêm" ("No longer within the vaccination age") block when this is certain at the young end of the birth-date range. For dose 1, certainty also requires that no later start-age bracket of the product group can still take it. Otherwise, show ⚪ with "Nhập ngày sinh đầy đủ" ("Enter the full date of birth") (reason `BIRTH_DATE_IMPRECISE`), even with an exact date of birth when a later bracket can still take dose 1. Certain also needs the earliest possible dates of the doses given (the start of an imprecise date's range; no stand-in date for an undated or implied dose 1): when F > L holds only from later possible dose dates → ⚪ "Có thể đã quá tuổi tiêm mũi tiếp theo — nhập ngày tiêm chính xác của mũi N để biết" ("The next dose may already be past the age limit — enter the exact date of dose N to find out") (reason `OUT_OF_AGE_UNCERTAIN`), and no next dose is drawn from the earliest dates (P1) |

**F05.5 Incomplete date of birth**
- **Month/year or year only** → age is a *range*; the engine evaluates both ends (the later end is capped at today). If the rule gives the same result at both ends of the range → recommend normally. Two ends differ only in bucket or block, next dose number, blocking reasons, maximum-age cap (a capped result and an uncapped one, or two caps with different last days), or, with no dose given, a shown date past the last allowed day, for one of the vaccines shown, of an older birth date of the range, under the version of the rules in effect on that date (F05.1), or a vaccine shown that no start-age bracket of its product takes at an older birth date of the range, or, while pregnant, in being a live-vaccine item (F05.7; two results that are not ⚪), never in dates alone; two ⚪ results that agree on these are the same result, whatever later versions of the rules their dates are checked against.
  - Differences that only change **how far away** a milestone is — between the "Chưa tới lịch tiêm" ("Not yet scheduled") block, 🟡 and ✅ "Đang theo phác đồ" ("On series") — are **not** different results: show the result of the later end with the estimate label.
  - Any difference involving 🟠, 🔴, out of age, a maximum-age cap or dose validity → ⚪ Chưa rõ ("Unclear"), with "Nhập tháng sinh để gợi ý chính xác hơn" ("Enter the birth month for a more accurate recommendation").
  - Dates driven by a minimum age or interval come from the **later** end (never remind before the minimum age); dates capped by a maximum age come from the **older** end (F05.4b).
- **Maximum age**: if the older end of the age range may already be over age but the young end is not certainly over age → ⚪ with "Nhập ngày sinh đầy đủ" ("Enter the full date of birth"). This hint replaces "Nhập tháng sinh để gợi ý chính xác hơn" ("Enter the birth month for a more accurate recommendation") whenever one date of birth of the range is out of age and another is not, or a compared result has an age-limit reason (a maximum age, a cap, catch-up or a pending rule change), or, while pregnant, two compared results that are not ⚪ differ in being live-vaccine items, whatever the precision of the date of birth.
- **Words when only some birth dates give the reason** (F05.13). Beside `DUE_CAPPED_BY_MAX_AGE`, `SERIES_MAY_NOT_COMPLETE` or `OUT_OF_AGE`, either hint is followed by " — bệnh này có giới hạn tuổi tiêm, có thể sắp hết hoặc đã quá" ("this disease has an age limit that may be close or already past"), and still no date. With `BIRTH_DATE_IMPRECISE`, `DOSE_AFTER_MAX_AGE`, `CATCH_UP_ASK_DOCTOR` and `RULE_CHANGE_PENDING` say "có thể" ("may"), because the reason can hold for only some of the possible birth dates.
- **Start-age bracket with no dose given yet**: each end of the birth-date range uses the start-age bracket (series) valid at that end, and the two results are compared as above. The range is split where the bracket choice changes, and the ends of every sub-range are compared; when all agree, the result takes the later end's series and products. So birth year 2011, no HPV dose, today 2026-11-10 is ⚪ "Nhập tháng sinh để gợi ý chính xác hơn" ("Enter the birth month for a more accurate recommendation"), since a birth on 2011-11-10 is 🟠. An age in a gap between two brackets uses the bracket above. Birth dates whose dates are checked against different later versions of the rules (F05.1) are different results (⚪ with the usual hint).
- **Age at vaccination** when both the date of birth and the vaccination date are ranges: if the two ends of the range give different series (e.g. Gardasil 9: 14 vs 15 years) → use the series with **more doses** and attach the estimate label. This rule applies only when doses exist (it is about the age at a recorded dose). A tie keeps every tied series, merged as the safest series (F05.3). Dose 1 for this matching is a dose counted as dose 1 under that bracket's own series at either end of the birth-date range, and also a level-4 dose without a number that may be dose 1; when neither gives one, the dose at position 1 or the earliest dated dose. With doses given, a bracket also matches a dose-1 age that may fall in the gap below it; with no date of birth, every bracket may match.
- **No date of birth** → do not compute age-based recommendations for a series with no dose given. For an in-progress series, only recommended milestones anchored on the birth date are replaced; milestones anchored on the first dose or the previous dose are computed normally, as are periodic boosters. Show the age schedule table so the user can compare on their own. Until F06 exists, the recommendations page shows no table.
  - A birth-anchored milestone of dose k: due date = max(earliest allowed date, previous dose + (milestone of dose k − milestone of dose k−1)), i.e. the recommended gap between milestones is kept (e.g. measles dose 2 = dose 1 + 9 months, not + 1 month); labeled estimated.
  - Age-based dose validation (minimum age, maximum age to start, maximum age to complete) is skipped; interval checks are kept.
  - The next dose is ⚪ (reason `NO_BIRTH_DATE`) if it has a minimum age that is not implied by dose 1's minimum age plus the minimum intervals, or if it has a maximum age to complete. The maximum age to start applies only to dose 1.
  - Rule set validation can check that a dose's minimum age ≤ dose 1's minimum age + the sum of the minimum intervals in between.

**F05.6 Sex left blank**
- Still show sex-dependent recommendations, with a note (e.g. "áp dụng cho nữ" ("applies to females")). The note waits until the rule set says which disease depends on sex. Today it does not, so no item has the note.
- **Who sees the pregnancy link.** The pregnant and planning flags are set on a page of their own (F05.7), reached by the link "Mang thai" ("Pregnancy") on "Sửa hồ sơ" ("Edit profile"). It comes after "Lưu" ("Save") and "Huỷ" ("Cancel"), because it leaves the form without saving what was typed there. The link is **hidden when sex is Male**, and for a child who is **certainly under 10 years old**: still under 10 on today's date in Vietnam when counted from the earliest birth date that the stored one allows (the first day of the month or the year). Otherwise it shows, with sex Female or blank: from the 10th birthday, for a birth year that leaves 10 possible, and with no birth date. The 10 is a product choice, not a medical rule.
- **With a stored status the link always shows**, also on a Male profile or a child's, so the status can always be seen and cleared.
- **Who sees the pregnancy line.** With no stored status, the recommendations page says that the advice is for someone who is not pregnant (F05.7) exactly where the link above shows: one rule decides both. A stored status has its line on every profile, whatever the sex or age.
- Hiding the link and the blank-sex note are rules of the app: the recommendation engine does not read sex, and a stored pregnant flag on a Male profile is still honoured.

**F05.7 Pregnant / planning a pregnancy flags**
- **The page.** It is titled "Mang thai" ("Pregnancy"), with the profile's nickname under the title. It has three choices: "Không, hoặc không muốn ghi" ("No, or I would rather not record it"), "Đang mang thai" ("Pregnant") and "Dự định mang thai" ("Planning a pregnancy"). The stored one is chosen; with none stored, the first. With "Đang mang thai" ("Pregnant") it asks for "Ngày dự sinh" ("Estimated delivery date"), typed as day, month and year. Saving the first choice clears the status. A due date that is not shown is neither saved nor checked.
- **Refused due dates.** A refused save keeps what was typed, marks what is wrong and says in text what to do:
  - an empty or half-filled date: "Hãy nhập đủ ngày, tháng, năm dự sinh." ("Enter the full day, month and year of the due date.")
  - a day that does not exist: "Ngày này không có thật. Hãy kiểm tra lại." ("This date does not exist. Check it.")
  - a year that does not have 4 digits, or is before 1900: "Năm cần đủ 4 chữ số, từ 1900 trở đi." ("The year needs 4 digits, from 1900 on.")
  - a date outside the window below: "Ngày dự sinh phải sau hôm nay và không quá 10 tháng nữa." ("The due date must be after today and at most 10 months ahead.")
- **Saving.** After "Lưu" ("Save") or "Huỷ" ("Cancel") the app goes to the profile's recommendations (F05.14), where, once the disclaimer is accepted, the pregnancy line shows the result. A save also says "Đã lưu hồ sơ “Bé Na”." ("Profile “Bé Na” was saved.") A deleted profile and a storage failure are told as on the profile form (F01.2, F01.4), and a deleted profile does not come back. Saving the status keeps the dose records, and saving the profile or a dose record keeps the status, also from a form that was opened before in another tab. A double tap on the link or on "Lưu" ("Save") changes nothing beyond the one save.
- **What the recommendations page says.** Above the groups it says for whom the advice is, with the link "Thông tin mang thai" ("Pregnancy information") to the page above. It forces no answer (P4). The engine reads a status that was not recorded as not pregnant, so the page says so (P1).

| Stored status | Line |
|---|---|
| none, on the profiles that F05.6 names | "Gợi ý này tính cho người không mang thai. Nếu đang mang thai hoặc dự định mang thai, hãy ghi vào hồ sơ." ("These suggestions are for someone who is not pregnant. If pregnant or planning a pregnancy, record it in the profile.") |
| pregnant, up to and on the estimated delivery date | "Đã ghi: đang mang thai, ngày dự sinh 01/05/2027. Hỏi bác sĩ trước khi tiêm bất kỳ vaccine nào." ("Recorded: pregnant, due 01/05/2027. Ask a doctor before any vaccine.") |
| pregnant, after the estimated delivery date | "Ngày dự sinh 01/11/2026 đã qua, nên gợi ý này tính cho người không còn mang thai. Nếu đang mang thai, hãy cập nhật ngày dự sinh." ("The due date 01/11/2026 has passed, so these suggestions are for someone who is no longer pregnant. If pregnant, update the due date.") It covers a late birth and a new pregnancy |
| planning a pregnancy | "Đã ghi: dự định mang thai. Gợi ý này tính cho người chưa mang thai; nếu đã mang thai, hãy sửa lại." ("Recorded: planning a pregnancy. These suggestions are for someone who is not pregnant yet; if now pregnant, correct it.") |

- **Pregnant**. On save, the estimated delivery date must be after today and at most 10 calendar months ahead, clamped to the last day of the target month. The flag counts as on through the estimated delivery date and turns off automatically the following day. The flag date (`setAt`) is the day in Vietnam on which the status is saved: the server records it for an account profile, and the device for a guest, by the same rules. A fresh date is recorded when there is no previous status, the previous status is planning or has lapsed, or the status changes. Editing the estimated delivery date while the pregnant flag is on keeps the flag date. The engine uses the flag date only for the look-back of `LIVE_VACCINE_BEFORE_PREGNANCY` below.
- **Planning a pregnancy**: remind the user to reconfirm after 6 months — **only via the in-app notification center**, not via email; if the user has not reconfirmed, the flag stays unchanged and the reminder keeps showing.
- Products have a **live vaccine** attribute (admin enters it with a source). When "Đang mang thai" ("Pregnant") is on:
  - Live vaccine products are removed from the products listed for an item. If no product remains and the item is in 🔴/🟠/🟡, it moves into the block **"Hoãn trong thai kỳ — hỏi bác sĩ"** ("Postponed during pregnancy — ask a doctor") and **no reminder email is sent** (F05.11 layer 8). If non-live products remain, the item stays in its bucket listing only those. While pregnant, a live product is also never the basis of an item's dates: the next-dose dates, the cap and the series used are computed from the non-live series alone. A candidate series (F05.3) whose product is live is ignored for them, whether or not a dose of it was given, as long as some non-live candidate series at the next dose still offers a non-live product (its product is not retired, or, for a generic series, it lists a non-live product) and is not out of age. Otherwise (for example every non-live candidate is out of age or its product is retired, or the doses given name a live product, so only that product's series are candidates) the item keeps the dates of the live series, and then it moves to "Hoãn trong thai kỳ — hỏi bác sĩ" ("Postponed during pregnancy — ask a doctor") as above. A date is therefore never shown that a remaining non-live product's rule rejects. An item is a live-vaccine item when every product it lists is live; an item with no listed product (a generic series that lists no product, a retired product's series, or a booster) is never postponed or noted. No explanation on the item names a live product's series (the safest-series, start-age and alternative-plan notes leave them out).
  - An item in 🔴/🟠/🟡 with no listed product says "Đang mang thai — hỏi bác sĩ vaccine này có dùng được không" ("Pregnant — ask a doctor whether this vaccine may be used"): the engine postpones only what it knows to be live, and it does not know this for a series or a booster without a listed product.
  - A live-vaccine item in the "Chưa tới lịch tiêm" ("Not yet scheduled") block or in ✅ "Đang theo phác đồ" ("On series") whose expected month is on or before the estimated delivery date shows no date, neither the month nor a last day, which could fall in the pregnancy: in ✅ it reads "Đang theo phác đồ — mũi tiếp: sau sinh, hỏi bác sĩ" ("On series — next dose: after delivery, ask a doctor") and in "Chưa tới lịch tiêm" ("Not yet scheduled") "Sau sinh — hỏi bác sĩ" ("After delivery — ask a doctor"). No item says "có thể tiêm từ" ("may be given from") or "hiện đã có thể tiêm" ("may already be given now") while pregnant: the note comes by the month of the due date, never by the earliest allowed date, so a live vaccine with a later due date has no note although its earliest date may have passed. When the date of birth is a range, the test runs per birth date: the earliest expected date over the birth dates whose products are all live is the one compared. The note's reason is `POSTPARTUM_ASK_DOCTOR`.
  - If a recorded dose may have been a live vaccine given in the 3 months before the pregnancy may have begun, or since, up to today → show "Có thể đã tiêm vaccine sống gần hoặc trong thai kỳ — hỏi bác sĩ" ("A live vaccine may have been given shortly before or during the pregnancy — ask a doctor") on that disease, whatever its group, and a collapsed group that holds it is open (reason `LIVE_VACCINE_BEFORE_PREGNANCY`). The window is [start - 3 months, today], where start is the earliest of the flag date, the estimated delivery date - 10 calendar months (clamped to the last day of the month) and today. Turning the flag on late therefore never shortens the window. A dose may be live if its catalog product is live, whatever diseases it lists, or if no catalog product that lists the disease is known for the dose while some catalog product that lists the disease is live. Retired products count in both cases. No product, a typed name, a product that does not list the disease and a product absent from the snapshot all leave the product unknown for this note. A possibly live dose counts if its date range overlaps the window or it is undated. A product absent from the snapshot can still count. An unknown product or date is so never less cautious than a known one. A record with a date problem never counts.
  - When the flag turns off automatically, these items return to the normal buckets, with their dates and the note "Sau sinh — hỏi bác sĩ" ("After delivery — ask a doctor"). The note (reason `POSTPARTUM_ASK_DOCTOR`) lasts **3 months after the estimated delivery date**, or until the disease has a dose record dated certainly after the estimated delivery date (an undated record or one whose date may fall before it keeps the note); the 3 months is a display constant (F05.2), not a medical value. Explicitly clearing the flag removes the pregnancy status and its derived notes, including "Sau sinh — hỏi bác sĩ" ("After delivery — ask a doctor").
- Vaccines commonly considered during pregnancy (tetanus, pertussis, influenza, RSV) are shown in a separate block **"Trong thai kỳ — hỏi bác sĩ về thời điểm"** ("During pregnancy — ask a doctor about timing"): not placed in the 5 buckets, no due date, no email; the TCMR label follows the product's label (F05.11 layer 4). An information-only disease on this list stays in the "Chỉ lưu trữ" ("Record only") block, with the note "Trong thai kỳ — hỏi bác sĩ về thời điểm" ("During pregnancy — ask a doctor about timing").
- The "before pregnancy" rule (MMR, varicella ≥ 3 months) applies when the "Dự định mang thai" ("Planning a pregnancy") flag is on. It only adds the note "Nên tiêm xong ít nhất 3 tháng trước khi mang thai" ("Should be completed at least 3 months before pregnancy") to the disease's normal assessment when it has a next dose (not to ✅ completed or ⚪), with the number and unit of the rule's lead time; it never creates 🔴 by itself. Emails never mention pregnancy or planning a pregnancy (F08).
- **Do not** give specific gestational-week milestones until there is a verified official source.

**F05.8 Scope of scheduled diseases**
- **TCMR** per TT 10/2024/TT-BYT (Circular 10/2024/TT-BYT) and TT 13/2026/TT-BYT (Circular 13/2026/TT-BYT): the 11 diseases of TT 10/2024 plus **pneumococcal** and **HPV**. The item "other diseases as prescribed by the Minister" is not scheduled.
- Pneumococcal, HPV, Rota are scheduled with **both TCMR and paid-service products**.
- Common paid-service vaccines: influenza, HPV, pneumococcal, Rota, MMR, varicella, hepatitis A, meningococcal, dengue (Qdenga), shingles (Shingrix).
- **RSV**: information-only during pregnancy (F05.7), not scheduled: outside pregnancy it is in the "Chỉ lưu trữ" ("Record only") block, and while pregnant it is in the "Trong thai kỳ" ("During pregnancy") block.
- Other diseases / vaccines remain in the catalog but are **not scheduled** → "Tham khảo bác sĩ" ("Consult a doctor").

**F05.9 Recalculation**
- Recommendations are recalculated when: the profile or history changes; a new rule set version is published or rolled back; over time (age increases, due milestones arrive).
- The recommendations page (F05.14) works the advice out from what is on the device, for the day in Vietnam. When the page becomes visible it reads the device again, so a pregnancy or a dose record saved in another tab counts, and a profile deleted there gives the not-found page. An open block stays open and the focus does not move.
- **A new day.** The page checks the day in Vietnam every minute and whenever it becomes visible. On a new day it works the advice out for that day at once with the engine it has, and downloads the rule set and the suspensions (F11.8) again. Until that download succeeds it says "Gợi ý này dùng bộ quy tắc tải ngày 24/12/2026, chưa cập nhật cho hôm nay." ("These suggestions use the rule set downloaded on 24/12/2026, not yet updated for today."), and after a failed download also has "Thử lại" ("Try again"). Offline the advice therefore stays, for the right day. The same holds when the user left the page before midnight and opens it again in the same tab. After a reload, or in a new tab, there is no advice without a network.
- When the new day's download shows that the page is older than the server, or ends in a fault, no advice shows, only the failure (F05.14): there may be a rule or a suspension that the page cannot read.
- The rule set and the suspensions are downloaded once per day in Vietnam, so a version or a suspension published during the day reaches an open page on the next day, or after a reload.

**F05.10 Invalid doses**
- **Too early**: a **level 1** dose that violates the minimum age, the minimum interval from the previous dose or the minimum interval from the first dose → is **not** counted as completing that dose; the disease is placed in ⚪ with "{mũi}: có thể sớm hơn khuyến cáo — hỏi bác sĩ có cần tiêm lại không" ("{dose}: may have been given earlier than recommended — ask a doctor whether it needs to be repeated").
- **After a maximum age**: dose 1 certainly given after the maximum age to start, or any dose certainly given after the maximum age to complete → ⚪ with "{mũi}: tiêm sau độ tuổi khuyến cáo — hỏi bác sĩ" ("{dose}: given after the recommended age — ask a doctor") (reason `DOSE_AFTER_MAX_AGE`; with an imprecise date of birth "{mũi}: có thể đã tiêm sau độ tuổi khuyến cáo — hỏi bác sĩ", "{dose}: may have been given after the recommended age — ask a doctor"); that dose is not counted.
- **Level 2–3** doses are checked at both ends of their today-capped date range [period start, min(period end, today)] (F04.2); a violation at only one end → ⚪ "{mũi}: chưa chắc đúng độ tuổi hoặc khoảng cách khuyến cáo — kiểm tra ngày của các mũi và ngày sinh, hoặc hỏi bác sĩ" ("{dose}: not certain to fit the recommended age or interval — check the dates of the doses and the birth date, or ask a doctor") (reason `DOSE_POSSIBLY_INVALID`), even when an overlap was resolved by dose numbers (a positive minimum interval between overlapping ranges always fails at one end).
- **Several candidate series** (F05.3): validation runs per candidate. `DOSE_AFTER_MAX_AGE` only when every candidate agrees; otherwise ⚪ `CHECK_PRODUCT_NAME` (some product unknown) or `MIXED_PRODUCTS` (all products named). When the candidates disagree, the engine never concludes "no dose given" or "out of age" from a dose not being counted. Candidates disagree when one gives `DOSE_AFTER_MAX_AGE` and another counts the dose (or is complete without checking it); a candidate that does not count it either does not disagree, and a possible violation under any candidate is kept.
- **Dose after a level-4 or implied dose**: the minimum interval to the undated predecessor cannot be checked, so it is waived — the dose is trusted (counted), the result is labeled estimated with "{mũi}: không kiểm tra được khoảng cách — đối chiếu sổ tiêm" ("{dose}: interval cannot be checked — compare with the vaccination record") (reason `INTERVAL_UNVERIFIABLE`), and the disease may reach ✅. Only that interval is waived: the minimum age, the maximum ages and the minimum interval from the first dose are always checked whenever the needed dates exist. If no placement of the undated dose(s) satisfies every constraint (given the dated neighbours and the birth-date range) → ⚪ (reason `DOSE_INVALID`), and one dose is not counted: the record that closes the undated run (the dated dose after it, the level-4 record beyond the series, or the last undated dose when the run ends the history), or, for unnumbered level-4 doses that fill no gap, the last of them by record ID; implied doses stay counted. When those unnumbered doses fit only at one end of the date ranges and some day inside the ranges leaves no placement that fits, the result is ⚪ `DOSE_POSSIBLY_INVALID` on the dated dose a placement moves (SAD §5.3 step 5). Undated doses are checked against the maximum ages at the earliest dates their neighbours allow. The minimum interval of dose j is never checked against dose j−2.
- **Alternative plans**: a recorded dose is valid if it satisfies the dose rule of at least one alternative plan; the plan is never inferred from it.
- **Rule versions**: a recorded dose is valid if it satisfies the rule in effect on its dose date **or** the rule in effect today; the next dose uses the rules in effect today (F05.1). The rule in effect on the dose date is a series, in effect on that date, of the dose's product (for a dose with no or another product, one that holds for every catalog product of the disease) whose start-age bracket may hold the age at dose 1; a version that accepts the dose only for part of the birth-date range or of the dose date range is a possible match, which turns a definite failure into ⚪ but never accepts the dose for certain; a series re-issued unchanged is not a separate version. Details: SAD §5.3 step 5.
- **Precedence**: if the person is certainly out of age and the series would still be incomplete even if every questioned dose were counted, the "Không còn trong độ tuổi tiêm" ("No longer within the vaccination age") block wins over these ⚪ results; if counting the questioned dose would complete the series, the ⚪ is kept (P1) (F05.11 layer 5).
- **Tolerance** (if any) is a rule field; admin enters it with a source; default 0. It is used **only when validating doses already given**, applies to the minimum age, the minimum interval and the minimum interval from the first dose, **never** to the maximum ages, and is never used to compute the earliest allowed date or the due date (P1). It is checked at both ends of the (today-capped) date range. It is given in days or weeks only, and it also applies when placing undated doses between dated ones (above).

**F05.11 Precedence**

When several states apply to one next dose, the first layer that applies (highest first) decides the bucket or block. Reasons from the layers it masks are kept with the assessment.
1. Information-only disease → "Chỉ lưu trữ" ("Record only") block.
2. Active acknowledged declaration (F04.6: already immune, doctor advised against, postponed until, chose not now) → "Đã ghi nhận" ("Recorded") block.
3. Suspension of the disease, series or rule (F11.8) → ⚪ "Tạm ngưng tính lịch — tham khảo bác sĩ" ("Scheduling suspended — consult a doctor"). The item shows this line only, and the live-vaccine note when it has one: the engine keeps the masked reasons, but they rest on what was suspended. It keeps its link to the page for one disease (F05.14).
4. Pregnant and the disease is on the "considered during pregnancy" list → "Trong thai kỳ" ("During pregnancy") block (F05.7).
5. **Certainly out of age** (F05.4a, judged at the young end of the birth-date range and from the earliest possible dose dates, F05.4b; for a level-4 previous dose: today ≥ maximum age to complete, regardless of earlier dose dates) → "Không còn trong độ tuổi tiêm" ("No longer within the vaccination age") block. This wins over the history-status defaults (option 1 including the adult quick button, option 2), over a level-4 previous dose, and over dose validity when the series would still be incomplete even if every questioned dose were counted (if counting the questioned dose would complete the series, keep ⚪ — P1). Rationale: F04.5 prioritizes what can be done now, and asking a 45-year-old about Rota or Hib is noise (P5). The block is never red, and collapsed unless a live-vaccine note opens it (F05.4a).
6. History-status defaults: ⚪ "Chưa nhập" ("Not entered") (F03.6 option 1, including the adult quick button "Bạn đã từng tiêm chưa?" ("Have you ever been vaccinated?")), ⚪ "Nên hỏi bác sĩ hoặc xét nghiệm" ("Ask a doctor or get tested") (option 2, F04.5).
7. Data ⚪: history declaration "chưa rõ" ("unknown", level 5), dose validity (F05.10), level-4 previous dose (F04.2), disagreement between the ends of an imprecise date of birth (F05.5), product uncertainty (F05.3), no date of birth (F05.5), a dose record whose date or product cannot be used (F05.1), no series in effect or a pending rule change (F05.1), catch-up (F05.2), a possibly additional dose (F05.2), possibly past the age limit (F05.4b).
8. The computed bucket (F05.4, F05.4b) or the "Chưa tới lịch tiêm" ("Not yet scheduled") block. Then, for a pregnant profile, live-vaccine items in 🔴/🟠/🟡 move to the "Hoãn trong thai kỳ" ("Postponed during pregnancy") block (F05.7).

Note: layer 5 above layer 6 reverses the earlier order in which "Chưa nhập" ("Not entered") came before the maximum-age check.

**F05.12 Periodic boosters**
- A periodic booster starts after the primary series is complete; its dose numbers continue those of the series, but its texts name no number (F05.13). A booster lists no product (a booster rule names none), and the catch-up age and the maximum-age conclusions of the series do not apply to it. At most one booster rule of a disease is in effect on any day. The booster uses the booster rule in effect today; when a later version of the disease's rules starts after today and on or before the booster's overdue date, that version must give a booster with the same dose number and the same earliest allowed, due and overdue dates, otherwise → ⚪ "Khuyến cáo sắp thay đổi — hỏi bác sĩ" ("The recommendation is about to change — ask a doctor") (reason `RULE_CHANGE_PENDING`, F05.1) and no date is shown.
- A disease that only has a periodic booster (e.g. adult influenza) is modelled as a one-dose series plus a booster.
- **"Every N months"** boosters: earliest allowed date = last dose + minimum interval; due date = the later of last dose + N months and the earliest allowed date, so a rule whose minimum interval is longer than N months never shows a due date before the earliest allowed date (P1); overdue date = due date + max(buffer, 7 days) (F05.4).
- **"By season"** boosters: earliest allowed date = last dose + minimum interval; due date = the later of the earliest allowed date and the start of the target window; overdue date = end of the window (no 7-day grace). The target window is the first window that starts after the last dose and ends after the later of today and the earliest allowed date, so a dose given in a window never makes that window due again. If the window passes without a dose, the next dose rolls to the next season's window (🟡 / ✅ / block); it is **never 🔴**.
- **Unknown last dose** — the last dose is at level 4, or, for a person at least 18 years old at the latest possible date of birth, the primary series is ⚪ because of the history (option 2, option 1 "Chưa nhập" ("Not entered"), level 5) with no dated dose record: follow the rule's behavior for an unknown last dose (F05.2). "Treat as due" → 🟠 with the estimate label, never 🔴 and no "Bạn đã tiêm chưa?" ("Have you been vaccinated yet?") email; "ask a doctor" → ⚪. Without a source the default is ⚪. When the series is ⚪ because of the history, the 🟠 also needs each later version of the rules that starts after today and on or before its overdue date to have a "treat as due" booster rule with the same dose number and overdue date; otherwise the item stays ⚪ because of the history. A booster that rests on assumed basic doses (`BOOSTER_DUE` without `COMPLETE`) says "Chưa rõ lịch sử tiêm nên tạm tính như đã tiêm đủ các mũi cơ bản — kiểm tra sổ tiêm, hoặc hỏi bác sĩ có cần tiêm từ đầu không" ("The history is unclear, so the basic doses are assumed complete — check the vaccination record, or ask a doctor whether to start from the first dose"). A booster that is due today only because no date is known shows no due date (F05.13).
- "Đã có miễn dịch" ("Already immune") cannot be chosen for a disease with a periodic booster rule, whatever the rule's validity window (F04.6); a stored one on a disease that later gains such a rule is ignored, so the booster is advised (F11.5).

**F05.13 Texts of a recommendation**

The engine returns a bucket or block, dates, products and reason codes; the app turns them into the Vietnamese lines below. Emails have their own wording (F08). The dates, numbers and names in the examples are placeholders.

- Every disease of the rule set is in exactly one group, that of the bucket or block the engine returned. Neither is ever worked out from dates or reason codes. A disease without an assessment, or an assessment with neither, is an error, never a missing line.
- Inside a group the engine's order stays. An empty group is left out.
- **Pregnant** here means that the stored status is pregnant and today is not after the estimated delivery date.

**Groups**, in this order. Those from "Chưa tới lịch tiêm" ("Not yet scheduled") on are collapsed, but one that holds a `LIVE_VACCINE_BEFORE_PREGNANCY` note is marked and open: it is the one note about something that has already happened.

| From the engine | Heading |
|---|---|
| `overdue` | 🔴 "Quá hạn / cần tiêm bù" ("Overdue / catch-up needed") |
| `due` | 🟠 "Đến hạn" ("Due") |
| `upcoming` | 🟡 "Sắp tới" ("Upcoming") |
| `unknown` | ⚪ "Chưa rõ" ("Unclear") |
| `unknown` with `FORGOT_CHILDHOOD` and without `SUSPENDED` | a group inside ⚪: "Nên hỏi bác sĩ hoặc xét nghiệm" ("Ask a doctor or get tested") |
| `complete` | ✅ "Đã hoàn thành" ("Completed") |
| `notYetScheduled` | "Chưa tới lịch tiêm" ("Not yet scheduled") |
| `outOfAge` | "Không còn trong độ tuổi tiêm — hỏi bác sĩ" ("No longer within the vaccination age — ask a doctor") |
| `infoOnly` | "Chỉ lưu trữ — không nhắc lịch" ("Record only — no reminders") |
| `acknowledged` | "Đã ghi nhận" ("Recorded") |
| `pregnancyDeferred` | "Hoãn trong thai kỳ — hỏi bác sĩ" ("Postponed during pregnancy — ask a doctor") |
| `inPregnancy` | "Trong thai kỳ — hỏi bác sĩ về thời điểm" ("During pregnancy — ask a doctor about timing") |

**Dates, products and labels.** A ⚪ item and an item of a block other than "Chưa tới lịch tiêm" ("Not yet scheduled") show no next-dose date and no last day, not even one that a reason holds; the dates the user recorded, in {mũi}, in a postponement and in the line about a stored record, do show. A month is that of the next dose's due date.

| When | Text |
|---|---|
| 🔴 🟠 🟡 | "Mũi 2" ("Dose 2"), or with `BOOSTER_DUE` "Mũi nhắc lại" ("Booster dose"); then "Ngày đến hạn: 10/01/2027" ("Due date: 10/01/2027") |
| the same with `BOOSTER_DUE`, `estimated`, and earliest date = due date = today | "Mũi nhắc lại" without a due date: the engine sets today because it knows no date, and the date would move every day |
| ✅ without a next dose | no line: the heading says it |
| ✅ with a next dose and `BOOSTER_DUE` | "Mũi nhắc lại dự kiến 09/2027" ("Booster expected 09/2027") |
| ✅ with any other next dose | "Đang theo phác đồ — mũi tiếp dự kiến 05/2027" ("On series — next dose expected 05/2027") |
| the same, pregnant, with `POSTPARTUM_ASK_DOCTOR` | "Đang theo phác đồ — mũi tiếp: sau sinh, hỏi bác sĩ" ("On series — next dose: after delivery, ask a doctor"), and no date |
| "Chưa tới lịch tiêm", today before the earliest allowed date | "Chưa tới tuổi tiêm — dự kiến 04/2035" ("Not yet of vaccination age — expected 04/2035") |
| "Chưa tới lịch tiêm", otherwise, not pregnant | "Theo lịch khuyến cáo — dự kiến 08/2027, hiện đã có thể tiêm" ("Per the recommended schedule — expected 08/2027, may already be given now"). The earliest allowed date is never in the future here, so its month says nothing |
| the same, pregnant | "Theo lịch khuyến cáo — dự kiến 08/2027" ("Per the recommended schedule — expected 08/2027") |
| "Chưa tới lịch tiêm", pregnant, with `POSTPARTUM_ASK_DOCTOR` | "Sau sinh — hỏi bác sĩ" ("After delivery — ask a doctor"), and no date |
| `products` | "Vaccine: A, B", exactly the ones the engine lists |
| 🔴 🟠 🟡 without `products`, pregnant | "Đang mang thai — hỏi bác sĩ vaccine này có dùng được không" ("Pregnant — ask a doctor whether this vaccine may be used") |
| a next dose with `SAFEST_SERIES`, and a dose of the disease with a typed vaccine name | "Chưa đối chiếu được tên vaccine đã nhập với danh mục — hỏi bác sĩ có cần thêm mũi này không" ("The entered vaccine name could not be matched with the catalog — ask a doctor whether this further dose is needed"): a typed name counts as no product, so a series that it completes can go on |
| `estimated` (F04.2) | "⚠️ dựa trên thông tin ước lượng" ("⚠️ based on estimated information"), except on a suspended disease |

**Reason codes.**

- **Where** a reason shows: "⚪" only on an unclear item; "dated" on 🔴 🟠 🟡 ✅ and "Chưa tới lịch tiêm" ("Not yet scheduled"); "both" on ⚪ and dated items.
- **{mũi}** is the stored dose that the reason names: "Mũi tiêm ngày 15/03/2020" ("Dose given on 15/03/2020"), "Mũi tiêm tháng 03/2020" ("Dose given in 03/2020"), "Mũi tiêm năm 2020" ("Dose given in 2020") or "Mũi tiêm không nhớ ngày" ("Dose with no remembered date"). When two doses of the disease have the same date, the catalog name (without the retired label) or typed name follows in brackets, if known. A product ID absent from the rule set adds no name. A reason about one dose starts with that dose, because "mũi này" ("this dose") has no meaning on an item about a disease.
- A ⚪ item shows every reason that the table places on it, in the engine's order, the same text once: no rule says which one is the main one.
- A suspended disease shows only the suspension, and `LIVE_VACCINE_BEFORE_PREGNANCY` when it is there. Its link to the page for one disease stays (F05.14).

| Code | Where | Params used | Text |
|---|---|---|---|
| `BIRTH_DATE_IMPRECISE` | ⚪ | `hint` | `birthMonth`: "Nhập tháng sinh để gợi ý chính xác hơn" ("Enter the birth month for a more accurate recommendation"); `fullBirthDate`: "Nhập ngày sinh đầy đủ" ("Enter the full date of birth"). With `DUE_CAPPED_BY_MAX_AGE`, `SERIES_MAY_NOT_COMPLETE` or `OUT_OF_AGE` beside it, either hint is followed by " — bệnh này có giới hạn tuổi tiêm, có thể sắp hết hoặc đã quá" ("this disease has an age limit that may be close or already past"), and still no date |
| `NO_BIRTH_DATE` | ⚪ | none | "Chưa có ngày sinh nên chưa tính được lịch — nhập ngày sinh trong hồ sơ" ("No birth date, so no schedule can be worked out — enter it in the profile") |
| `INVALID_DATE` | ⚪ | `dose` | "{mũi}: ngày tiêm không hợp lệ — sửa lại ngày tiêm" ("{dose}: the date is not valid — correct it") |
| `OUT_OF_RANGE` | ⚪ | `dose` | the same |
| `UNEXPECTED_VALUE` | ⚪ | `dose` | the same |
| `DATE_IN_FUTURE` | ⚪ | `dose` | "{mũi}: ngày tiêm sau hôm nay — kiểm tra lại ngày tiêm" ("{dose}: the date is after today — check it") |
| `DATE_BEFORE_BIRTH` | ⚪ | `dose` | "{mũi}: ngày tiêm sớm hơn ngày sinh — kiểm tra lại ngày tiêm hoặc ngày sinh" ("{dose}: the date is before the birth date — check the dose date or the birth date") |
| `UNKNOWN_PRODUCT` | ⚪ | `dose` | "{mũi}: vaccine đã ghi không có trong danh mục hiện tại — nhập lại tên vaccine theo sổ tiêm" ("{dose}: the recorded vaccine is not in the current catalog — enter its name again from the vaccination record"). The saved ID is absent from this rule set (F11.3) |
| `OVERLAPPING_ESTIMATED_DATES` | ⚪ | none | "Không rõ mũi nào tiêm trước — nhập ngày chính xác hơn hoặc số thứ tự của các mũi" ("It is unclear which dose came first — enter more exact dates or the dose numbers") |
| `NUMBERING_CONFLICT` | ⚪ | none | "Số thứ tự mũi bị trùng hoặc không khớp với ngày tiêm — kiểm tra lại số thứ tự và ngày tiêm" ("A dose number is repeated or does not match the dates — check both") |
| `DOSE_INVALID` | ⚪ | `dose` | "{mũi}: có thể sớm hơn khuyến cáo — hỏi bác sĩ có cần tiêm lại không" ("{dose}: may have been given earlier than recommended — ask a doctor whether it needs to be repeated") |
| `DOSE_AFTER_MAX_AGE` | ⚪ | `dose` | "{mũi}: tiêm sau độ tuổi khuyến cáo — hỏi bác sĩ" ("{dose}: given after the recommended age — ask a doctor"). With `BIRTH_DATE_IMPRECISE`: "{mũi}: có thể đã tiêm sau độ tuổi khuyến cáo — hỏi bác sĩ" ("{dose}: may have been given after the recommended age — ask a doctor") |
| `DOSE_POSSIBLY_INVALID` | ⚪ | `dose` | "{mũi}: chưa chắc đúng độ tuổi hoặc khoảng cách khuyến cáo — kiểm tra ngày của các mũi và ngày sinh, hoặc hỏi bác sĩ" ("{dose}: not certain to fit the recommended age or interval — check the dates of the doses and the birth date, or ask a doctor") |
| `DOSE_POSSIBLY_EXTRA` | ⚪ | `dose` | "{mũi}: bổ sung ngày tiêm, tên vaccine của mũi này hoặc ngày sinh để tính lịch" ("{dose}: add this dose's date or vaccine name, or the date of birth, to work out the schedule"). If the vaccine is known and offered, choose it in the dose form. Typing a name does not identify the product to the engine (F11.3) |
| `PREVIOUS_DOSE_DATE_UNKNOWN` | ⚪ | `dose` | "{mũi}: cần kiểm tra sổ tiêm / hỏi bác sĩ" ("{dose}: check the vaccination record / ask a doctor") |
| `CHECK_PRODUCT_NAME` | ⚪ | none | "Kiểm tra tên vaccine trong sổ tiêm" ("Check the vaccine name in the vaccination record"). If the record identifies a product offered by the form, choose it there |
| `MIXED_PRODUCTS` | ⚪ | none | "Chưa rõ áp dụng lịch của loại vaccine nào cho các mũi đã tiêm — hỏi bác sĩ" ("It is unclear which vaccine's schedule applies to the doses given — ask a doctor"). The code also comes after a single dose with a typed name, so the text does not say that several types were used |
| `OUT_OF_AGE_UNCERTAIN` | ⚪ | `numbers` | "Có thể đã quá tuổi tiêm mũi tiếp theo — nhập ngày tiêm chính xác của mũi 1, 2 để biết" ("The next dose may already be past the age limit — enter the exact date of doses 1, 2 to find out") |
| `NO_SERIES_IN_EFFECT` | ⚪ | none | "VaxBook hiện không có lịch tiêm cho bệnh này" ("VaxBook has no schedule for this disease at present") |
| `CATCH_UP_ASK_DOCTOR` | ⚪ | none | "Lịch tiêm bù — hỏi bác sĩ" ("Catch-up schedule — ask a doctor"). With `BIRTH_DATE_IMPRECISE`: "Có thể cần lịch tiêm bù — hỏi bác sĩ" ("May need a catch-up schedule — ask a doctor") |
| `RULE_CHANGE_PENDING` | ⚪ | none | "Khuyến cáo sắp thay đổi — hỏi bác sĩ" ("The recommendation is about to change — ask a doctor"). With `BIRTH_DATE_IMPRECISE`: "Khuyến cáo có thể sắp thay đổi — hỏi bác sĩ" ("The recommendation may be about to change — ask a doctor") |
| `NOT_ENTERED` | ⚪ | none | "Chưa nhập — kiểm tra sổ tiêm" ("Not entered — check the vaccination record"), or, when the disease has a recorded dose, "Chưa nhập mũi tiếp theo — kiểm tra sổ tiêm" ("The next dose is not entered — check the vaccination record"); with `variant: everVaccinated` and no `SUSPENDED`, the question of F03.6 and its quick buttons take the place of this line |
| `FORGOT_CHILDHOOD` | ⚪ | none | no line: the heading of its group says it. With `variant: everVaccinated` and no `SUSPENDED`, the question of F03.6 and its quick buttons come first on the item |
| `DECLARED_UNKNOWN` | ⚪ | none | "Chưa rõ đã tiêm hay chưa — bác sĩ có thể chỉ định xét nghiệm kháng thể hoặc tiêm bù" ("Unclear whether vaccinated — a doctor may order an antibody test or catch-up vaccination"). While pregnant: "Chưa rõ đã tiêm hay chưa — đang mang thai, hãy hỏi bác sĩ trước khi tiêm" ("Unclear whether vaccinated — you are pregnant, so ask a doctor before any vaccination"): for a live vaccine the first sentence would speak of "tiêm bù" ("catch-up vaccination") to a pregnant person |
| `SUSPENDED` | ⚪ | none | "Tạm ngưng tính lịch — tham khảo bác sĩ" ("Scheduling suspended — consult a doctor") |
| `DUE_CAPPED_BY_MAX_AGE` | both | `lastDay` | "Hạn chót 23/07/2026" ("Last day 23/07/2026"). On ⚪ without `BIRTH_DATE_IMPRECISE`, no date: "Bệnh này có giới hạn tuổi tiêm, có thể sắp hết — hỏi bác sĩ sớm" ("This disease has an age limit that may be close — ask a doctor soon") |
| `SERIES_MAY_NOT_COMPLETE` | both | `lastDay` | On ⚪ as the row above. Otherwise "Có thể không kịp đủ phác đồ — hỏi bác sĩ sớm. Mũi này chỉ còn tiêm được đến hết ngày 12/08/2026" ("May not be able to complete the series — ask a doctor soon. This dose can only be given until 12/08/2026"). Not "Hạn chót": that is the last day that still leaves room to finish the series. While pregnant, with `POSTPARTUM_ASK_DOCTOR`, only the first sentence, "Có thể không kịp đủ phác đồ — hỏi bác sĩ sớm.", because the second holds a date |
| `BOOSTER_DUE` | dated | none | part of the dose line above. Without `COMPLETE` also: "Chưa rõ lịch sử tiêm nên tạm tính như đã tiêm đủ các mũi cơ bản — kiểm tra sổ tiêm, hoặc hỏi bác sĩ có cần tiêm từ đầu không" ("The history is unclear, so the basic doses are assumed complete — check the vaccination record, or ask a doctor whether to start from the first dose"). With `COMPLETE`, no due date shown (above) and a dose with no remembered date: "Có mũi tiêm không nhớ ngày nên tạm tính như đã đến hạn — nhập ngày tiêm nếu biết, hoặc hỏi bác sĩ" ("A dose has no remembered date, so the booster is assumed due — enter the date if known, or ask a doctor") |
| `ALTERNATIVE_PLANS` | dated | none | "Có nhiều lịch tiêm cho mũi này — hỏi bác sĩ" ("There is more than one schedule for this dose — ask a doctor") |
| `SAFEST_SERIES` | dated | `candidates` | "Mỗi loại vaccine có thể có lịch riêng. VaxBook tính theo hướng an toàn nhất: nhiều mũi nhất, khoảng cách dài nhất. Đã so các lịch: A, B, lịch chung" ("Each vaccine may have its own schedule. VaxBook takes the safest: the most doses and the longest intervals. Schedules compared: A, B, the general schedule"). A series without a product is "lịch chung" ("general schedule"). With fewer than two different names the last sentence is left out (F05.3) |
| `AGE_AT_START_UNCERTAIN` | dated | none | "Chưa chắc phác đồ nào đúng với tuổi lúc tiêm mũi đầu — hỏi bác sĩ" ("It is not certain which series fits the age at the first dose — ask a doctor") |
| `INTERVAL_UNVERIFIABLE` | dated | `dose` | "{mũi}: không kiểm tra được khoảng cách — đối chiếu sổ tiêm" ("{dose}: interval cannot be checked — compare with the vaccination record") |
| `PRODUCT_NOT_IN_CATALOG` | dated | none | "Chưa đối chiếu được tên vaccine đã nhập với danh mục — hỏi bác sĩ đã đủ mũi chưa" ("The entered vaccine name could not be matched with the catalog — ask a doctor whether the series is complete"). A typed name is never matched against the catalog, even if it spells a catalog name (F04.1) |
| `PRE_PREGNANCY` | dated; "Đã ghi nhận" with a postponement or "Tôi chọn không tiêm lúc này" | none | "Nên tiêm xong ít nhất 3 tháng trước khi mang thai" ("Should be completed at least 3 months before pregnancy"). The number and unit ("ngày", "tuần", "tháng" or "năm": day, week, month or year) are the `leadTime` of the disease's `prePregnancy` rule in effect today |
| `POSTPARTUM_ASK_DOCTOR` | dated | none | pregnant: in place of every date, see above. After the due date: "Sau sinh — hỏi bác sĩ" ("After delivery — ask a doctor"), beside the dates |
| `IMPLIED_EARLIER_DOSES` | both | `numbers` | "Tính như đã tiêm mũi 1, 2 dù chưa có trong lịch sử — kiểm tra lại số thứ tự mũi" ("Counted as if doses 1, 2 were given, although they are not in the history — check the dose numbers") |
| `SWITCHED_PRODUCT` | both | none | "Đổi loại vaccine giữa chừng — hỏi bác sĩ" ("Vaccine type switched mid-series — ask a doctor") |
| `LIVE_VACCINE_BEFORE_PREGNANCY` | every item, in every group | none | "Có thể đã tiêm vaccine sống gần hoặc trong thai kỳ — hỏi bác sĩ" ("A live vaccine may have been given shortly before or during the pregnancy — ask a doctor"). Its group is marked, so it is open |
| `IN_PREGNANCY` | "Chỉ lưu trữ", "Đã ghi nhận" | none | "Trong thai kỳ — hỏi bác sĩ về thời điểm" ("During pregnancy — ask a doctor about timing"). In its own block the heading says it |
| `DECLARED_IMMUNE` | "Đã ghi nhận" | none | "Đã có miễn dịch (xét nghiệm / đã mắc)" ("Already immune (test / had the disease)") |
| `DECLARED_DOCTOR_ADVISED_AGAINST` | "Đã ghi nhận" | none | "Bác sĩ khuyên không tiêm" ("Doctor advised not to vaccinate") |
| `DECLARED_POSTPONED_UNTIL` | "Đã ghi nhận" | none | "Hoãn đến 01/03/2027" ("Postpone until 01/03/2027"), with the date of the stored declaration |
| `DECLARED_DECLINED` | "Đã ghi nhận" | none | "Tôi chọn không tiêm lúc này" ("I choose not to get vaccinated at this time") |
| `COMPLETE` | never | none | the heading says it |
| `ON_TRACK` | never | none | the line of the next dose says it |
| `OUT_OF_AGE` | "Đã ghi nhận" | none | with a postponement or "Tôi chọn không tiêm lúc này": "Có thể đã quá độ tuổi tiêm — hỏi bác sĩ" ("The vaccination age may have passed — ask a doctor"). Elsewhere no line: the heading says it. A ⚪ item can hold it for only some birth dates |
| `INFO_ONLY` | never | none | the heading says it |
| `PREGNANCY_DEFERRED` | never | none | the heading says it |
| `FIRST_DOSE_DATE_ASSUMED` | never | none | the estimate label, which always comes with it |

**Stored records.** What an item says about the stored declaration of its disease (F04.6). The first row that fits counts; a row with "also" adds its line to the rows before it. Whether an acknowledged record is in force is always read from the block that the engine returned, never from the date.

| Stored | Text on the item |
|---|---|
| an acknowledged record, on an item in "Đã ghi nhận" ("Recorded") | the line of its `DECLARED_*` code above |
| a postponement or "Tôi chọn không tiêm lúc này" there, with `OUT_OF_AGE` | also "Có thể đã quá độ tuổi tiêm — hỏi bác sĩ" ("The vaccination age may have passed — ask a doctor") |
| the same, with neither `OUT_OF_AGE` nor `COMPLETE`, on a disease with an age limit (F05.4a) | also "Bệnh này có giới hạn tuổi tiêm — hỏi bác sĩ sớm" ("This disease has an age limit for vaccination — ask a doctor soon"), with no date |
| a postponement or "Tôi chọn không tiêm lúc này" there, with `PRE_PREGNANCY` | also the line of that code above |
| any of the four acknowledged records there, with `IN_PREGNANCY` | also "Trong thai kỳ — hỏi bác sĩ về thời điểm" ("During pregnancy — ask a doctor about timing") |
| any record, on an item that shows a suspension | nothing new: the item shows the suspension only (F05.11), and the link. An acknowledged record wins over a suspension, so it is in the rows above |
| any record, on an item of "Chỉ lưu trữ" ("Record only"); "Đã có miễn dịch" ("Already immune") that the engine ignores | "Ghi nhận “Đã có miễn dịch (xét nghiệm / đã mắc)” không được dùng cho bệnh này." ("The record “Already immune (test / had the disease)” is not used for this disease.") The name in quotes is that of the stored record |
| a postponement on its date or later | "Ghi nhận “Hoãn đến 01/03/2027” đã hết hạn. Gợi ý cho bệnh này tính như khi chưa ghi nhận gì." ("The record “Postpone until 01/03/2027” has ended. The suggestion for this disease is as if nothing had been recorded.") |
| "Không nhớ", on a ⚪ item with `DECLARED_UNKNOWN` | the line of that code above |
| "Không nhớ" otherwise, or "Chưa tiêm mũi nào", on a disease without a dose record | "Đã ghi ngày 26/12/2026: không nhớ đã tiêm hay chưa." ("Recorded on 26/12/2026: does not remember whether vaccinated.") or "Đã ghi ngày 26/12/2026: chưa tiêm mũi nào." ("Recorded on 26/12/2026: no dose given.") |
| one of these two, on a disease with a dose record | the same line, then "Bệnh này đã có mũi tiêm, nên gợi ý tính theo các mũi đã nhập." ("This disease has doses, so the suggestion follows the doses entered.") In "Chưa nhập xong" ("Not finished entering") also "Nếu còn mũi chưa nhập, hãy xoá ghi nhận này." ("If some doses are not entered yet, delete this record.") |

**F05.14 The recommendations page**

Each profile has a page of its recommendations at `/ho-so/:id`, reached by the link "Gợi ý tiêm" ("Vaccination suggestions") on the list of profiles (F03.4) and on the history page (F04.1). Until the disclaimer is accepted it shows the disclaimer in place of the advice (F02.2). The page's own data shows at once, from the device. The engine is downloaded only after the tick. The dose form (F04.1) and the page for one disease (F04.6) start it too, once the disclaimer is accepted, without waiting for it and without a word when it fails, so that a save there can warn (F04.4) and lead to the automatic exit (F03.6) also in a new tab. It is about 1.1 MB the first time and then comes from the browser's cache. No other page starts it.

From top to bottom:
1. The title "Gợi ý tiêm" ("Vaccination suggestions") and under it the profile's nickname, so that nobody reads another child's advice.
2. The links "Lịch sử tiêm" ("Vaccination history"), "Sửa hồ sơ" ("Edit profile") and "Về danh sách hồ sơ" ("Back to the list of profiles"). They are there also with the disclaimer, while loading and after every failure.
3. The lines that apply: those of the table below, the pregnancy line (F05.7), the line for "Chưa nhập xong" ("Not finished entering", F03.6) and the lines for a disease that is no longer in the catalog (F04.1, and below for a record). On a new day, also the line of F05.9. After a failure there is no advice for them to be about, so only the failure shows.
4. The groups of F05.13. The five buckets are open, with "Nên hỏi bác sĩ hoặc xét nghiệm" ("Ask a doctor or get tested") inside ⚪. The blocks are collapsed, each opened by a control that says how many diseases it holds, "Xem 5 bệnh" ("See 5 diseases"), and whose accessible name adds the heading of its block, "Xem 5 bệnh, Chưa tới lịch tiêm" ("See 5 diseases, Not yet scheduled"); a block with a live-vaccine note is open at first, and opens when such a note comes while the page is open. Every item has the standard disclaimer line (F05.4a). No sentence says that nothing is due.

| When | Text |
|---|---|
| the rule set is illustrative | "Đây là dữ liệu minh hoạ, chưa được kiểm chứng. Không dùng để quyết định tiêm." ("This is illustrative data that has not been verified. Do not use it to decide on vaccination.") |
| loading | "Đang tính gợi ý… Lần đầu có thể mất một lúc." ("Working out the suggestions… The first time can take a while.") |
| always, with the advice | "Tính cho ngày 25/12/2026, theo bộ quy tắc illustrative-vn-s2." ("Worked out for 25/12/2026 with rule set illustrative-vn-s2.") |

**The quick buttons.** An item that asks (F03.6) shows the question with its three buttons, "Đã tiêm" ("Vaccinated"), "Chưa tiêm" ("Not vaccinated") and "Không nhớ" ("Don't remember"). Its other lines, the standard disclaimer line and the link to the record stay. The question names the group of its buttons for assistive technology.

- After an answer the page stays where it is, without jumping to its top, and works the advice out again. The focus goes to the name of the answered disease, in its new place; when that place is a collapsed block, the block opens. The status line says what was stored, and nothing about the result:

| Answer | Status line |
|---|---|
| "Đã tiêm" | "Đã lưu một mũi tiêm phòng Sởi, không nhớ ngày. Nếu biết ngày tiêm, hãy sửa trong “Lịch sử tiêm”." ("A dose against Measles with no remembered date was saved. If you know the date, change it in “Vaccination history”.") |
| "Chưa tiêm" | "Đã ghi về Sởi: chưa tiêm mũi nào." ("Recorded about Measles: no dose given.") |
| "Không nhớ" | "Đã ghi về Sởi: không nhớ đã tiêm hay chưa." ("Recorded about Measles: does not remember whether vaccinated.") |

- When the answer takes the profile out of "Chưa nhập xong" ("Not finished entering"), the status line also says so, on its own line (F03.6). Then the page goes to its top, where that line can be seen, and the focus to its heading, as after every other save: the message is about the whole profile.

- When the question no longer stands (F03.6), its text shows at the item of that disease in its new place, with its block open. It is announced, and the focus goes to the name of the disease, as after an answer: the user would otherwise only see the question vanish.
- While an answer is being stored, the page takes no other answer, from the keyboard either. For half a second after the items have moved it takes no taps, so a double tap cannot answer the item that moved under the finger.

**The link to a record.** An item whose disease can have a record or has one (F04.6), in every group, has a link to the page for that disease: "Ghi nhận" ("Record"), or "Sửa ghi nhận" ("Change the record") when a record is stored. Its accessible name adds the disease, "Ghi nhận, Sởi" ("Record, Measles"), "Sửa ghi nhận, Sởi" ("Change the record, Measles"). In a collapsed block it shows once the block is open. The history page has no such link.

**Records of a disease no longer in the catalog** give no item. Beside the line about its doses (F04.1), the page says "Có ghi nhận cho bệnh không còn trong danh mục, nên không được dùng cho gợi ý nào." ("There is a record for a disease no longer in the catalog, so no suggestion uses it.") and lists each with a link: "Xem ghi nhận “Bác sĩ khuyên không tiêm”, ghi ngày 26/12/2026" ("See the record “Doctor advised not to vaccinate”, recorded on 26/12/2026"). The profile holds no name for such a disease, so with more than one the links are numbered: "Xem ghi nhận 1: “…”, ghi ngày …" ("See record 1: “…”, recorded on …").

**Failures.** A failure never shows a group, also not an older one. A new day whose download fails is not one (F05.9): that advice is for today. The app never reloads by itself.

| Failure | Text | What the user can do |
|---|---|---|
| a tab with an old version blocks the data | the text of F01.2, on every page that reads the data | "Thử lại" ("Try again") |
| the rule set or the engine cannot be downloaded | "Không tải được phần tính gợi ý. Dữ liệu của bạn vẫn còn trên thiết bị này." ("What works out the suggestions could not be downloaded. Your data is still on this device.") | "Thử lại" ("Try again") |
| the engine's code cannot be loaded | "Không tải được phần tính gợi ý. Hãy kiểm tra kết nối mạng rồi tải lại trang." ("What works out the suggestions could not be downloaded. Check the connection, then reload the page.") | "Tải lại trang" ("Reload the page") |
| the page is older than the server | "VaxBook đã có bản mới. Hãy tải lại trang để tiếp tục." ("VaxBook has a new version. Reload the page to continue.") | "Tải lại trang" ("Reload the page") |
| the engine refuses the profile's data | "Không tính được gợi ý từ dữ liệu của hồ sơ này. Hãy kiểm tra ngày sinh trong hồ sơ và ngày giờ trên thiết bị." ("No suggestions can be worked out from this profile's data. Check the birth date in the profile and the date and time on the device.") | the link "Sửa hồ sơ" ("Edit profile") |
| a fault, or any other error, such as a browser without WebAssembly | "VaxBook gặp lỗi nên không tính được gợi ý. Dữ liệu của bạn vẫn còn trên thiết bị này." ("VaxBook has a fault and cannot work out the suggestions. Your data is still on this device.") | nothing on this page |

### F06 — Age schedule table

- **Public version** (guests can view it, good for SEO): rows = diseases (with sub-rows per product line, e.g. Japanese encephalitis 3 types, HPV Gardasil / Gardasil 9, hepatitis A / A+B); columns = age milestones (0–18 months by month; 2–18 years by year; groups 19–26, 27–45, 46–64, ≥ 65); cells have 3 states: **Lịch tiêm chuẩn / Lịch tiêm khuyến cáo (tiêm bù) / Không khuyến cáo** ("Standard schedule / Recommended schedule (catch-up) / Not recommended"), with the number of doses.
- **Personalized version**: highlight the profile's current age column and mark the doses already given.
- **Mobile**: no grid; show a list by age group, tap to see details. The full grid only on large screens.
- The table is generated from the **same rule set** that the recommendation engine uses (single source of truth). Its "Không khuyến cáo" ("Not recommended") cells match the "Không còn trong độ tuổi tiêm" ("No longer within the vaccination age") block only for **age-based** states; a state that depends on a profile's dose dates (the next dose no longer fits before the maximum age, F05.4b) has no cell equivalent (F05.4a).
- The top of the table (both the public and the personalized version) has the standard disclaimer line (F10.1 tier 2). The public version does not require the disclaimer tick (F02.2).

### F07 — Disease & vaccine catalog

- **Disease**: name, short description, the products that protect against it, source. Show "Có sản phẩm TCMR" ("TCMR product available") if at least one product has a TCMR label still in effect.
- **Product**: name, manufacturer, country of manufacture, diseases it protects against (many-to-many relationship), series by starting age, live vaccine attribute, source (package insert if available).
- **TCMR labels** are attached per **product × target group** (age from–to, sex, birth year if any), with an effective date from–to and a scope note — because the same disease can have both TCMR and paid-service products.
- Each disease / product page has the standard disclaimer line (F10.1 tier 2).
- **"Xem tại VNVC / Long Châu" ("View at VNVC / Long Châu") link**: admin enters the product page URL manually. Do not collect data from their sites.
- **No prices** in the MVP.

### F08 — Notifications

- **In-app notification center** (bell icon) + **"sắp đến hạn" ("due soon") banner** on the recommendations page.
- **Reminder email**: sent **7 days** and **1 day** before the due date (defined in F05.4; for a dose capped by the maximum age, the capped due date, F05.4b). Plus **one single** "Bạn đã tiêm chưa?" ("Have you been vaccinated yet?") on the **7th day after the due date** if there is still no dose; not repeated. With a buffer of 7 days or less this is the overdue date (due date + max(buffer, 7 days), F05.4). Items in the blocks outside the 5 buckets (F05.4a, including "Chưa tới lịch tiêm" ("Not yet scheduled")) and ⚪ items do not get email; a booster shown 🟠 as "treat as due" after an unknown last dose gets no "Bạn đã tiêm chưa?" ("Have you been vaccinated yet?") email (F05.12).
  - **Grouped per account**: each account receives **at most one** email per day, covering every dose of every profile whose due date is exactly 7 days or 1 day after the send date, or that is **exactly 7 days past the due date** (e.g. "Sắp đến hạn: Bé Na – Rota mũi 2; Mẹ – Cúm mùa" ("Due soon: Bé Na – Rota dose 2; Mom – seasonal flu")). Each (dose, due date, milestone) is sent only once.
  - Content is **recomputed at send time** using the current data and rule version: if the dose has been recorded, the profile has been deleted, reminders have been turned off for the profile, or the due date has changed, nothing is sent based on the old due date.
  - Due dates based on estimated dates are marked "(ước lượng)" ("(estimated)").
  - Only sent when the user has consented to receive reminder emails (F02.3).
  - **Subject and preview line are always neutral** (e.g. "VaxBook: bạn có lịch nhắc mới" ("VaxBook: you have a new reminder")): no nickname, disease name, or vaccine name.
  - The email body contains no date of birth, lot number, notes, or vaccination place; it **never** mentions pregnancy or planning a pregnancy; the email ends with the standard disclaimer line.
  - Content is reminders only: **no** advertising, no promotions.
- **Notification settings**: turn email on / off (this is the same as recording or withdrawing consent for "Nhận email nhắc lịch" ("Receive reminder emails"); turning it back on requires ticking consent again); turn reminders on / off **per profile**; the "Thông báo đẩy" ("Push notifications") item shows a **"Sắp có"** ("Coming soon") label.
- Guests: in-app banner only, no email, no bell.

**F08.1 Notification events**
| Event | In app | Email | Guest |
|---|---|---|---|
| Dose due in 7 days / 1 day | Yes | Yes (grouped) | Banner only |
| 7 days past the due date and the dose is not yet recorded ("Bạn đã tiêm chưa?" ("Have you been vaccinated yet?"), once) | Yes | Yes (grouped) | Banner only |
| Reconfirm "Dự định mang thai" ("Planning a pregnancy") | Yes | No | Banner only |
| Re-ask "Tôi chọn không tiêm lúc này" ("I choose not to get vaccinated at this time") after 12 months (F04.6) | Yes | No | Banner only |
| "Hoãn đến [ngày]" ("Postpone until [date]") date reached (F04.6) | Yes | No | Banner only |
| A rule / disease under "Tạm ngưng tính lịch" ("Scheduling suspended") (F11.8) affects the profile | Yes (grouped with the row below) | No | Banner |
| The profile's recommendation changes bucket or due date because of a new rule version / rollback | One grouped notification, with a link to the change notes (F10.2) | No | Banner on the next open |

### F09 — Vaccination history printout

- A print page (print from the browser / save as PDF) of the full history of **one profile**: disease, product, date (with precision), dose number, vaccination place, lot number.
- Footer: *"Do người dùng tự khai, không phải giấy xác nhận y tế"* ("Self-reported by the user, not a medical certificate") + disclaimer.

### F10 — Data transparency & disclaimer

**F10.1 4-tier disclaimer**
1. Onboarding: mandatory tick, versioned (F02.2).
2. **Standard disclaimer line** "Tham khảo · Nguồn: … · Hỏi bác sĩ trước khi tiêm" ("For reference · Source: … · Ask a doctor before vaccination") — a single template, shown **everywhere a schedule or recommendation is displayed**: recommendation cards, the "sắp đến hạn" ("due soon") banner, notification center items, reminder emails, the top of the age schedule table (both versions), disease / product pages. While the rule set has no sources, the line on the recommendations page is "Tham khảo · Hỏi bác sĩ trước khi tiêm" ("For reference · Ask a doctor before vaccination"), without "Nguồn: …", and no update date or TCMR label shows; a real rule set is not served before it has all three (F05.4a).
3. Printout footer (F09).
4. "Về dữ liệu" ("About the data") page (F10.2).

**F10.2 "Về dữ liệu" ("About the data") page**
- Data sources: VNVC vaccination booklet (printed edition, publication year unknown); TT 10/2024/TT-BYT; TT 13/2026/TT-BYT; product package inserts.
- **Source priority order**: Bộ Y tế (Ministry of Health) documents > package inserts > booklets / websites of vaccination chains. Where they differ, note it clearly.
- Update date and version number of the current rule set, with plain-language **change notes** for each version (F11.5).
- State clearly: the data is reviewed by AI and the operator, **not yet validated by a doctor** (update when it is).
- Beta period: data is **not backed up** and may be lost if the server fails; users should download their data periodically. Once backups exist: how long deleted data remains in backups (F01.4).
- The operator **does not manually recover accounts** when a user loses access to their email (F01.6).
- Nonprofit product, run by an individual; how to contact / report errors.

**F10.3 "Báo sai dữ liệu" ("Report a data error")**
- A button on every recommendation, every disease, every product, every cell of the age schedule table. Guests can also submit.
- Reports **store only**: error type (wrong dose / wrong interval / wrong age / wrong TCMR label / wrong source / potentially harmful / other), description, reference source (optional), ID of the reported object (rule / disease / product / table cell), rule set version number at the time of reporting.
- **Do not** store the account, profile, or nickname. Directly above the description field: "Vui lòng không ghi tên, ngày sinh hay thông tin sức khoẻ của người thật." ("Please do not enter the names, dates of birth, or health information of real people.")
- Reports go into the admin queue (F11.6); they can be turned into a changeset via MCP (F12) after screening.

### F11 — Admin

- **F11.1** Only admin (the project owner) has access. The admin pages only manage the catalog, rules, and the error report queue; there are **no** screens to view, search, or edit users' accounts, profiles, or vaccination histories (aggregate counts only).
- **F11.2** Manage: diseases, products, product–disease relationships, series, rules (all types in F05.2), TCMR labels (per product × target group, with effective dates and scope note), citations, provider links.
- **F11.3 Changeset**: every medical / catalog data change goes through a **changeset** (a bundle of add / edit / delete). Delete is **soft delete**.
  - A soft-deleted product stays in the catalog with its series. The dose shows the name followed by "Không còn trong danh mục" ("No longer in the catalog") in parentheses in the history. On its own dose the name is still an option, with the label below the select. For another dose of that vaccine, type its name. A saved retired product counts as unknown when choosing candidate series (F05.3), and does not count as off-catalog. When the current rule set lacks a saved ID, for example after a rollback, the edit option reads "Vaccine đã ghi" ("The recorded vaccine"). The text below the select and in the history is "Vaccine không còn trong danh mục" ("The vaccine is no longer in the catalog"). The ID is kept until the user chooses something else. If the typed name of a retired vaccine leaves a dose possibly additional and the results differ, the recommendation stays ⚪ `DOSE_POSSIBLY_EXTRA` (F05.2).
- **F11.3a Changeset lifecycle**: Draft → Pending review → Approved → Published; plus two states, Rejected and Stale.
  - MCP only edits changesets in **Draft** state. Submitting for review locks it into a **numbered revision**; any later edit creates a new revision, returns it to Draft, and invalidates the previous review + test results.
  - Admin approves exactly one revision number.
  - Each changeset records its **base version**. When the current version has changed → the changeset becomes **Stale**, must be updated to the new version (with a warning if the same field was edited) and reviewed + tested again.
- **F11.4 Approval**: view the diff against the current version, view the AI review results (F13) and the test case run results; approve or reject. Citations to sources marked "(CHƯA KIỂM CHỨNG)" ("(UNVERIFIED)") or to superseded sources are flagged with a warning on the approval page. The admin sees rule set validation problems (F05.2) in Vietnamese; the messages of the checks added in v1.3 are: `AFTER_SERIES_NOT_IN_EFFECT` "Quy tắc nhắc lại có hiệu lực vào ngày phác đồ cơ bản của nó không có hiệu lực — giới hạn thời gian hiệu lực của quy tắc trong thời gian hiệu lực của phác đồ" ("The booster rule is in effect on a day its primary series is not — keep the rule's validity window within the series' window"); `RULE_VALIDITY_BOUNDED` "Quy tắc có ngày hết hiệu lực — kiểm tra quy tắc thay thế (nếu có) cho cùng các ngày" ("The rule has an end date — check that its successor, if any, gives the same dates"); `DUE_PAST_BRACKET_MAX` "Ngày đến hạn hoặc quá hạn của mũi 1 có thể rơi vào nhóm tuổi bắt đầu phía trên, vốn có tuổi tối đa riêng — kiểm tra các nhóm tuổi bắt đầu" ("Dose 1's due or overdue date can fall in the start-age bracket above, which has its own maximum age — check the start-age brackets"); `PRE_PREGNANCY_NO_LIVE_PRODUCT` "Quy tắc trước mang thai cho bệnh không có vaccine sống trong danh mục — kiểm tra thuộc tính vaccine sống" ("Before-pregnancy rule for a disease with no live vaccine in the catalog — check the live vaccine attribute"). The checks added in v1.5 use `EXTRA_DOSE_PRODUCT_OFFERED_BEFORE_MAX_AGE` "Phác đồ có thể đề xuất vaccine này ở độ tuổi mà quy tắc mũi bổ sung được phép vẫn tách mũi tiêm ra làm mũi bổ sung — kiểm tra tuổi tối thiểu và khoảng cách tối thiểu của phác đồ" ("The series can offer this vaccine at an age at which the allowed additional dose rule still sets the dose aside as additional — check the series' minimum ages and minimum intervals"); `FIRST_DOSE_MIN_AGE_ABOVE_REACH` "Tuổi tối thiểu của mũi 1 có thể muộn hơn độ tuổi mà nhóm tuổi bắt đầu này nhận mũi 1 thay cho nhóm tuổi phía dưới, nên mũi 1 tiêm đúng ngày đã đề xuất có thể bị coi là không hợp lệ — kiểm tra tuổi tối thiểu của mũi 1 và các nhóm tuổi bắt đầu" ("Dose 1's minimum age can be later than the age at which this start-age bracket takes over dose 1 from the bracket below, so a dose 1 given on the recommended date can be judged invalid — check dose 1's minimum age and the start-age brackets").
- **F11.5 Publish & rollback**
  - Publish conditions (all 4 required): (1) the latest revision has review results from **all 5 roles** (F13); (2) no high-severity finding remains in Open state; (3) no failing test cases remain; (4) every scheduling rule has at least one citation that gives a **specific location** (article / clause / page).
  - Publishing creates a **new rule set version**, with plain-language **change notes** (shown in F10.2).
  - **Rollback** always creates a new version whose content equals the target version, requires a reason, and does not require re-review (the target version has already passed the gate); all open changesets become Stale. Rollback **keeps** every suspension (F11.8) currently in effect, even when the target version was created before the suspension; a suspension is lifted only via a changeset per F11.8. A suspension that names something the current version does not have is ignored, and so is a disease declaration of a disease the current version does not have; neither ever blocks a profile's recommendations. A stored "Đã có miễn dịch" ("Already immune") on a disease that later gains a periodic booster rule is ignored, so the booster is advised (F04.6).
- **F11.6 Error report queue**: list of reports from F10.3; states New → **Screened** (admin has read it and redacted personal information, if any) → In progress → Resolved / Dismissed (reason required); linked to changesets. Reports of type "potentially harmful" go to the top of the queue.
- **F11.7 Audit log** (append-only, no edit / delete): every change with who proposed it (admin or AI, and which role), timestamp, citation; approve / reject (with revision number); publish; rollback (with reason); suspend / restore scheduling (with reason); finding dismissal (with reason); every MCP write command.
- **F11.8 Suspension (suspend scheduling; emergency safety valve)**
  - Admin suspends scheduling for **a series (Series), a special rule (Rule), or a disease** when a dangerous error is found in the published version. Individual dose rules are not suspended on their own (to avoid a "half-correct" series).
  - Suspending a series → only the items that series produced, including an item whose shown dates were checked against that series as a later version (F05.1) and, with an imprecise date of birth, an item that series produced for some possible dates of birth. This already covers a series that only some possible dates of birth keep within its age limits. When an item comes out the same whether a possibly additional dose (F05.2) is counted or set aside, suspension also covers it when that series produced it with the dose set aside. Suspension also covers an item whose shown dates reach the day from which that series, re-issued unchanged from a series that produced the item, is in effect. A re-issue with other rules is already a later version. The item's series list does not change. Suspending a rule → only the items produced by that rule: a booster rule's booster, an additional-dose rule's item when it set a dose aside or made one possibly additional, a same-product rule's item when it gave the switch warning, a before-pregnancy rule's item when it added its note (F05.7). Suspending a booster rule also covers a booster whose dates were checked against that rule as a later version (F05.12), including the booster from the history. The series used in that check count as series against which the booster's dates were checked as a later version (F05.1, F05.12). Suspending an additional-dose rule also covers an item whose shown dates were checked against that rule as a later version (F05.1, F05.12) when, on that check, the rule set a dose aside or made one possibly additional. Suspending a disease → all items of that disease. These items show in ⚪ with the label **"Tạm ngưng tính lịch — tham khảo bác sĩ"** ("Scheduling suspended — consult a doctor"), unless a higher layer of F05.11 applies (layer 1 information-only disease → "Chỉ lưu trữ" ("Record only"); layer 2 active acknowledged declaration → "Đã ghi nhận" ("Recorded")). The corresponding cell in the F06 table shows "Tạm ngưng — hỏi bác sĩ" ("Suspended — ask a doctor"). **Immediately cancel** related reminder emails.
  - The action creates a new version, **requires a reason**, and is **exempt** from the F11.5 publish conditions (exempt from AI review and testing) because it only makes recommendations more cautious (P1).
  - Restoring scheduling must go through a normal changeset (meeting the F11.5 conditions).
  - Only admin can do this, in the admin pages; MCP does not have this permission.

### F12 — MCP server for admin

- **Admin only**, authenticated with a private key.
- Scope: **catalog and rule set only**. **No** access to user data.
- Tools:
  - Read the catalog, rules, versions, changesets, and error reports in **Screened** state (F11.6).
  - **Create / update changesets** (Draft state only) containing add / edit / delete operations.
  - **Add** review results to a changeset (cannot edit / delete existing results).
  - Run the recommendation engine on **simulated profiles** (test cases).
  - Compare rules against source documents.
- Changing a test case's **expected result** is a separate operation in the changeset, labeled "Đổi kỳ vọng kiểm thử" ("Test expectation changed") in the diff.
- **Not allowed**: publish, approve, rollback, suspend scheduling, change finding status. Only admin performs these actions, in the admin pages.

### F13 — Multi-role AI review

| Role | Checks |
|---|---|
| Pediatrician / preventive medicine doctor | Clinical logic, catch-up rules |
| Pharmacist | Cross-check against package inserts: doses, minimum / maximum age, dose intervals |
| Health law / regulatory | Cross-check against TT 10/2024, TT 13/2026; TCMR labels |
| Data testing (QA) | Consistency; generate test cases (e.g. "7-month-old baby not vaccinated against Rota → past the maximum age to start") |
| Content editor | Neutral tone, not phrased as a medical order, easy to understand |

- **When**: mandatory before every publish; on admin request; monthly periodic review of new documents.
- Output: a list of findings with **severity** (high / medium / low) and **citation**. Findings without a source are shown as "chưa có căn cứ" ("unsupported").
- Any **high**-severity finding in Open state → blocks publishing (F11.5).
- AI review **does not replace** qualified professionals (see §8).

**F13.1 Finding lifecycle**
- States: **Open** → **Fixed** (linked to the changeset revision) or **Dismissed** (reason required; for high severity, a counter-source is required).
- Only admin changes finding status, in the admin pages.

**F13.2 Minimum mandatory test cases** (QA generates and maintains them; every changeset must run through them)
- Newborn hepatitis B + 6in1 × 3 → ✅, no product-switch warning.
- Rota with unknown product → safest series (F05.3).
- Rotarix dose 1 + RotaTeq dose 2 → not completed, with product-switch warning.
- 7-month-old baby not vaccinated against Rota → no longer within the age to start.
- Dose given before the minimum age / before the minimum interval has passed → not counted (F05.10).
- Overlapping estimated vaccination dates → ⚪ (F04.2).
- Gardasil 9 started at estimated age 14–15 → 3-dose series, estimate label (F05.5).
- Pregnant + live vaccine due → "Hoãn trong thai kỳ" ("Postponed during pregnancy") block, no email (F05.7).
- Profile "Chưa nhập xong" ("Not finished entering"), 6-month-old baby, 0 records → every due milestone before the moment the option was chosen is ⚪ "Chưa nhập" ("Not entered"), no 🔴, except diseases certainly out of age, which go to the "Không còn trong độ tuổi tiêm" ("No longer within the vaccination age") block (F03.6, F05.11).
- Profile "Chưa nhập xong" ("Not finished entering"), due milestone **after** the moment the option was chosen → computed normally (🟠 / 🔴, with email) (F03.6).
- 5-week-old baby, 6in1 earliest at 6 weeks, due at 2 months → 🟡 (F05.4).
- Rollback to a version from before the suspension → the suspension is still kept (F11.5).
- 45-year-old adult, option 1 or 2, no records yet → quick button "Bạn đã từng tiêm chưa?" ("Have you ever been vaccinated?") for diseases still within age (e.g. hepatitis B), no 🔴 until "Chưa tiêm" ("Not vaccinated") is selected; diseases certainly out of age (e.g. Rota, Hib) go to the "Không còn trong độ tuổi tiêm" ("No longer within the vaccination age") block (F03.6, F05.11).
- 45-year-old adult, option 3 "Chưa tiêm mũi nào" ("Not vaccinated with any dose yet") → computed normally, may have 🔴 (F03.6).
- ≥ 1 dose given, next dose more than 6 months away → ✅ "Đang theo phác đồ" ("On series") (F05.4).
- "Đã có miễn dịch" ("Already immune") for tetanus → cannot be selected (F04.6).
- Buffer 0: today = due date → 🟠; today = due date + 7 days → 🔴 (F05.4).
- No dose given, first milestone more than 6 months away → "Chưa tới lịch tiêm" ("Not yet scheduled") block, no email (F05.4a).
- Series with a maximum age to complete and a first-dose-anchored milestone after it (e.g. maximum age to complete 20 years, dose 2 at first dose + 12 months, dose 1 at 19 years 7 months) → 🟠 "hạn chót" ("last day"), `DUE_CAPPED_BY_MAX_AGE`, never 🔴; the same with a month-precision date of birth uses the older end (F05.4b). These are test inputs, not medical values.
- RotaTeq dose 1 at 14 weeks, today 29 weeks → dose 2 still shown, `SERIES_MAY_NOT_COMPLETE` (F05.4b).
- Rotarix dose 1 + RotaTeq dose 2 given after Rotarix's maximum age to complete (before RotaTeq's) → ⚪ `MIXED_PRODUCTS` (F05.3, F05.10).
- Rule set with alternative plans of different dose counts in one series → rejected by validation (F05.2).
- Rotarix dose 1 at 16 weeks 4 days → ⚪ `DOSE_AFTER_MAX_AGE` (F05.10).
- HPV dose 1 dated, dose 2 level 4, dose 3 dated with a feasible placement → ✅ estimated, `INTERVAL_UNVERIFIABLE`; with no feasible placement → ⚪ `DOSE_INVALID` (F05.10).
- No date of birth, measles dose 1 given → dose 2 due = dose 1 + 9 months, estimated (F05.5).
- Birth year only, straddling the HPV 9–14 / 15–45 years boundary, no dose → each end uses its own start-age bracket (F05.5).
- 3-year-old with one Rota dose at level 4 → "Không còn trong độ tuổi tiêm" ("No longer within the vaccination age") block (F05.11).
- "Chưa nhập xong" ("Not finished entering"), 1 of 3 pertussis doses entered → still "Chưa nhập xong" ("Not finished entering"), dose 2 stays ⚪ "Chưa nhập" ("Not entered") (F03.6).
- "Không nhớ thời nhỏ" ("Don't remember childhood") chosen for an infant; a childhood milestone due after that moment → computed normally (F04.5).
- Off-catalog product, series complete per the catalog → ✅ with `PRODUCT_NOT_IN_CATALOG` (F05.3).
- Month-precision date of birth, one end 🟡 and the other "Chưa tới lịch tiêm" ("Not yet scheduled") → not ⚪ (F05.5).
- "Đã có miễn dịch" ("Already immune") for a disease that has dose records → "Đã ghi nhận" ("Recorded") (F04.6).
- Seasonal booster window passes without a dose → next season, never 🔴 (F05.12).
- Pregnant, live and non-live products available for the same disease → only non-live products listed (F05.7).

---

## 5. Conceptual data model

> Conceptual level, for the SAD to detail; not a schema.

```
── User data ────────────────────────────────────────────────────────────────────
Account ──< ProfileMembership >── Profile
              (role, is_self,        ├──< DoseRecord ──< DoseRecordDisease >── Disease
               notify_enabled)       │     (optional product_id, free-text product name,  (dose number
                                     │      date + precision, place, lot number,            per disease)
                                     │      notes, record source = "self-entered")
                                     ├──< DiseaseDeclaration (disease, created at,
                                     │      kind = history: unknown / confirmed not vaccinated
                                     │      | acknowledged: already immune / doctor advised against vaccination /
                                     │        postponed until date / chose not to vaccinate)
                                     ├── PregnancyStatus (pregnant + estimated delivery date / planning, flag date)
                                     └── (nickname, date of birth + precision, sex,
                                          history status = not finished entering / doesn't remember childhood / not vaccinated / finished entering,
                                          with the time it was selected)

── Catalog & rules (all belong to one RuleSetVersion) ────────────────────────────
RuleSetVersion ──< Disease (scheduled / information-only / information-only during pregnancy; considered during pregnancy), Product (live vaccine attribute), ProductDisease,
                   Series (disease required; product optional; start age range — required when a (disease, product)
                           pair has several series; stage; optional catch-up age; alternative plans, same dose count)
                     ──< Dose rule (recommended milestone, minimum / maximum age, minimum interval from previous /
                                    first dose, buffer, tolerance),
                   Rule (disease-level: periodic booster — every N months or by season window, behavior when the
                         last dose is unknown; pre-pregnancy; allowed additional dose; same-product requirement;
                         each with an optional validity window),
                   TCMR label (product × target group, effective from–to, scope note),
                   Citation ──> SourceDocument (specific location: article / clause / page),
                   ProviderOffering ──> Provider (VNVC, Long Châu)   [MVP: URL only]
                   + change notes
Changeset (base version, status) ──< Revision ──< ChangeOperation (add / edit / soft delete)
                                                   ──< AIReviewFinding (role, severity, source, status)
                                                   ──< TestRun ──> TestCase (simulated profile, expected result)

── Other ─────────────────────────────────────────────────────────────────────────
FeedbackReport (not linked to account / profile), Notification, EmailDispatch (dose × due date × milestone sent),
ConsentRecord (type, text version, timestamp, account level or account–profile pair, consent / withdraw),
DisclaimerAcceptance (version), RuleSuspension (series / rule / disease, reason — carried into every later version, including versions created by rollback, until restored via a changeset), AuditLog (append-only)
```

Key points:
- `Profile` is an **independent entity**, not owned directly by `Account`. The relationship goes through `ProfileMembership`.
- `is_self` ("Me") and reminder settings live on the **membership**, not on `Profile` — because "Me" is a relationship between a user and a profile.
- All medical data (`DoseRecord`, `PregnancyStatus`, flags…) is attached to `profile_id`, **never** to `account_id`.
- A dose record is linked to a **disease** via `DoseRecordDisease` (required ≥ 1); the product is optional.
- `DiseaseDeclaration` has two kinds with different precedence (F04.6): a **history** declaration yields to the disease's dose records and overrides the history status; an **acknowledged** declaration wins while active, even when dose records exist. The creation date bounds which milestones a "chưa rõ" ("unknown") declaration covers (F04.2).
- The reminders feature adds the declaration re-ask date and pregnancy reconfirmation date (F08.1).
- A recommendation always references the `RuleSetVersion` used to compute it.
- Every catalog entity has a **stable ID that is never reused** across versions, so users' dose records can always reference it.
- Date of birth and dose dates are always stored **with their precision**.
- User data is hard deleted; catalog & rules are soft deleted.

---

## 6. Design for extension

| Future feature | Preparation in the MVP |
|---|---|
| **Pricing & price sync** | `Provider` and `ProviderOffering` already exist; later add `PriceSnapshot` (price, price type — single / pre-order / package, recorded date, source) attached to `ProviderOffering`. The price data source must be a replaceable layer (manual entry → automated source when permitted) |
| **Web push** | The notification model separates "content" from "delivery channel"; settings already have a "Thông báo đẩy — Sắp có" ("Push notifications — Coming soon") item |
| **Profile sharing** | `ProfileMembership` is many-to-many with `role` (MVP only `owner`; later add `editor`, `viewer`) |
| **Transfer a profile to another account** | Only a `ProfileMembership` change (add the new owner, remove the old owner). Medical data does not need to move because it is attached to `profile_id` |
| **Split a profile into its own account** | Create a new `Account` (via email invitation) + transfer membership as above; `is_self` is set on the new account's membership |
| **Consent on transfer / split** | `ConsentRecord` per (account, profile) pair **already exists from the MVP** (F03.5); the new account only needs to record its own consent |
| **Ownership log** | `AuditLog` records every membership change |
| **Google sign-in** | Accounts are identified by email; the sign-in method is a separate component |
| **OCR of record photos, VNeID sync** | `DoseRecord` has a "record source" field (self-entered / OCR / synced) |
| **Underlying conditions, travel, occupation** | The rule engine accepts an extensible set of "conditions" (MVP only has pregnant / planning a pregnancy) |
| **English** | Catalog / rule content is separated from the UI so it can be translated |
| **Rule set backup via git** (high priority, post-MVP) | Endpoint that exports every version / changeset / finding (no personal data); a daily GitHub Action commits to `rules-data/`; restore command (SAD §14) |

---

## 7. Seed data

1. **VNVC vaccination booklet (printed)** — AI transcribes it into structured data → AI roles cross-check → admin approves.
2. **TT 10/2024/TT-BYT** (Circular 10/2024/TT-BYT) and **TT 13/2026/TT-BYT** (Circular 13/2026/TT-BYT) — cross-check TCMR labels; add pneumococcal, HPV. The detailed PCV / HPV schedule in the appendix of TT 13/2026 **(UNVERIFIED)**.
3. **Package inserts** — for Qdenga, Shingrix, RSV (not in the booklet) and each product's series.
4. **Rabies, cholera** — information display only, no scheduling.
5. When the VNVC booklet differs from Bộ Y tế (Ministry of Health) documents → **the Ministry of Health document takes precedence** and the difference is noted.

---

## 8. Risks & mitigations

| Risk | Level | Mitigation |
|---|---|---|
| **Wrong medical rules** (dosage, interval, age) | Highest | Principle P1; cite sources; 5-role AI review + test cases; block publishing when there are high-severity errors; report-error button; 4-tier disclaimer; recommend a one-time doctor / pharmacist check before public launch |
| **Personal data protection** | Medium | Luật BVDLCN 91/2025 (Law 91/2025/QH15 on Personal Data Protection) and Nghị định 356/2025 (Decree 356/2025/ND-CP) apply based on data processing, not on profit motive; no exemption for individuals found yet **(UNVERIFIED)**. Mitigation: minimal collection (P4), separate consent items, deletable data, encryption, no user data given to AI/MCP |
| **Outdated data** (new circulars, new products) | Medium | Monthly AI review of new documents; show the rule set update date |
| **Users drop off** (doses spaced months / years apart) | Medium | Reminder emails grouped per account; no flood of red warnings (P5) |
| **AI review confidently wrong** | Medium | AI has no publish permission; admin approves every changeset; findings must include a source |

---

## 9. Launch

- **Closed beta** by invitation (a few dozen families we know): AI review + admin approval is enough.
- **Public**: recommend an additional one-time check of the rule set, of the texts of a recommendation (F05.13), of the wording of the recommendations page (F05.14), of the quick buttons and the automatic exit (F03.6), of the warnings after a save (F04.4) and of the page for one disease (F04.6), by a doctor or pharmacist. The project owner decides the timing.

---

## 10. Handoff to the SAD

SAD topics to decide (not part of this document):
- Overall architecture, front-end / back-end technology, hosting (domestic or abroad).
- Guest data storage in the browser and the mechanism to move it to an account.
- Rule engine design (rule representation, assessment, testing, versioning).
- Email sending service, reminder sending schedule.
- MCP server architecture and AI review flow.
- Security, encryption, admin / MCP authentication.

---

## Appendix A — Decision log

| # | Decision |
|---|---|
| Q1, Q27, Q43, Q44 | One account, many profiles; supports individual users; UI derived from the number of profiles; "Me" profile is optional |
| Q2 | Reference tool, with disclaimer, cites sources |
| Q3 | No history sync from VNeID / chain accounts; users enter data themselves |
| Q4, Q18, Q19 | Pricing dropped from the MVP; designed to add VNVC + Long Châu prices later |
| Q5 | Nonprofit |
| Q6 | Recommendations by age, sex, history, interval, catch-up + pregnancy flag |
| Q7, Q22 | Guest mode; email OTP sign-in only |
| Q8, Q29, Q45 | No web push; notification center + reminder emails 7 days / 1 day ahead, grouped per account, on / off per profile |
| Q9 | Mobile-first web, Vietnamese, basic PWA |
| Q10 | 5-level dose date precision, computed in the safe direction |
| Q11 | Pick the disease first, product optional, supports combination vaccine doses |
| Q12 | Hybrid recommendation by disease / product, warning on switching manufacturer |
| Q13 | 5 result buckets, TCMR / Dịch vụ ("Paid service") labels (no prices shown) |
| Q14 | Medical data approved by admin, versioned and sourced |
| Q15 | No profile sharing yet; many-to-many data model |
| Q16 | Printable vaccination history |
| Q17, Q36 | Working name: VaxBook (an app with the same name exists in South Africa; vaxbook.com is already registered by someone) |
| Q20 | Province not asked; note that TCMR may not yet be rolled out locally |
| Q21 | TCMR (11 diseases in TT 10/2024 + pneumococcal + HPV) + common paid-service vaccines are scheduled; RSV is information-only |
| Q23 | Pregnancy flag with estimated delivery date, auto-expires |
| Q24 | Move guest data to an account; delete individual profiles |
| Q25 | Operated by an individual; closed beta first |
| Q26, Q33, Q34, Q39 | MCP for admin: add / edit / delete via changeset; 5-role AI review; admin approves and publishes |
| Q28 | "Không nhớ lịch sử thời nhỏ" ("Don't remember childhood history") → bucket "Nên hỏi bác sĩ hoặc xét nghiệm" ("Ask a doctor or get tested") |
| Q30 | Catalog without prices, with VNVC / Long Châu links |
| Q31, Q40 | Seed data from the VNVC booklet; Ministry of Health documents take precedence when they differ |
| Q32 | Public + personalized age schedule table; list view on mobile |
| Q35 | Public launch: recommend an additional one-time expert check |
| Q37 | Minimal collection: email, nickname, date of birth (4 levels), sex (optional); no photos |
| Q38 | 4-tier disclaimer, "Về dữ liệu" ("About the data") page, "Báo sai dữ liệu" ("Report a data error") button |
| Q42 | Handling incomplete date of birth / sex |
| (after Q45) | Designed ahead for splitting a profile into its own account / transferring a profile to another account |
| Review 1 | 13 direct edits (due date definition, safest series, invalid doses, changeset lifecycle, email…) |
| Q46 | History status question when creating a profile; "Chưa nhập xong" ("Not finished entering") shows ⚪; adults get the quick button "Bạn đã từng tiêm chưa?" ("Have you ever been vaccinated?") |
| Q47 | Blocks outside the 5 buckets: "Không còn trong độ tuổi tiêm" ("No longer within the vaccination age"), "Chỉ lưu trữ" ("Record only"), "Đã ghi nhận" ("Recorded"); doses > 6 months go into ✅ "Đang theo phác đồ" ("On series") |
| Q48 | "Bạn đã tiêm chưa?" ("Have you been vaccinated yet?") email, sent once on day 7 after the due date |
| Q49 | Per-disease record: immune / doctor advised against vaccination / postponed / chose not to vaccinate |
| Q50 | No consent to storage → guest mode; withdraw consent → delete server data, keep the account; "Quyền riêng tư" ("Privacy") section |
| Q51 | "Tạm ngưng tính lịch" ("Suspend scheduling") safety valve for admin |
| Q52 | Change email, "Tải dữ liệu của tôi" ("Download my data"), no manual restore |
| Q53 | Per-profile consent confirmation for other adults; one shared confirmation for children |
| Regression review | 7 edits (the 🟠/🟡 gap, rollback keeps suspensions, timestamp of "Chưa nhập xong" ("Not finished entering"), the "đã xác nhận chưa tiêm" ("confirmed not vaccinated") status…) |
| Q54 | Quick button "Bạn đã từng tiêm chưa?" ("Have you ever been vaccinated?") for adults on options 1 and 2; option 3 is computed normally |

---

## Appendix B — v1.1 changes (2026-11-10, following the SAD)

| # | Change | Source |
|---|---|---|
| B1 | Terminology: `ProfileDiseaseStatus` / "trạng thái bệnh" ("disease status") → `DiseaseDeclaration` / "khai báo theo bệnh" ("disease declaration"); add Assessment, Bucket, Block, Next dose | GLOSSARY.md, SAD Q7, Q15 |
| B2 | F01.4, F10.2: the beta has no backups; state this clearly on the "Về dữ liệu" ("About the data") page | SAD Q22, Q31, ADR-0007 |
| B3 | F11.8: suspension targets are Series, Rule or Disease | SAD Q8 |
| B4 | §6: add "Rule set backup via git" (high priority, post-MVP) | SAD Q30 |
| — | The 13 semantic gaps in the recommendation engine found by the prototype (SAD §5.6 B1–B13) are **settled in v1.2** (Appendix C) | SAD §5.6 |

---

## Appendix C — v1.2 changes (2026-11-11, engine semantics)

Decisions EQ1–EQ27 from the engine-semantics decision session (owner-approved). Numbered EQ to avoid clashing with Q1–Q54 (Appendix A) and B1–B4 (Appendix B). Where a later item refines an earlier one, the later item wins.

| # | Decision (summary) | Settles SAD §5.6 | Spec sections changed |
|---|---|---|---|
| EQ1 | Overdue date = due date + max(buffer, 7 days); 7 days is an engine display constant; 🟠 on the due date, 🔴 from due + 7; a capped dose is never 🔴 | B1 | F05.2, F05.4, F08 |
| EQ2 | No dose yet and dose 1 due more than 6 months away → new block "Chưa tới lịch tiêm" ("Not yet scheduled"): collapsed, not red, no email, not in the attention level | B2 | F03.4, F05.4, F05.4a, F08 |
| EQ3 | Due date after the maximum age → `DUE_CAPPED_BY_MAX_AGE` (superseded by EQ15) | B3a | F05.4b |
| EQ4 | Series can no longer be completed → `SERIES_MAY_NOT_COMPLETE`, informational (superseded by EQ15) | B3b | F05.4b |
| EQ5 | All alternative plans in one series must have the same dose count (rule set validation); otherwise separate series by product / non-overlapping start age, one plan, or not scheduled | B4 | F05.2, F05.4a |
| EQ6 | Merge order: alternative plans within each series → latest dates across candidate series → maximum-age cap | B5 | F05.3, F05.4a |
| EQ7 | Doses given after a maximum age → ⚪ `DOSE_AFTER_MAX_AGE`, not counted; one-end violation → `DOSE_POSSIBLY_INVALID`; validation per candidate; level 2–3 ranges capped at today for ordering, validation and next dose | B7a | F04.2, F05.10 |
| EQ8 | Dose after a level-4 / implied dose: interval to the undated predecessor waived, dose counted, estimated, `INTERVAL_UNVERIFIABLE`; never check dose j against j−2 | B7b | F04.2, F05.10 |
| EQ9 | No birth date (superseded by EQ19) | B8 | F05.5 |
| EQ10 | No dose yet: each end of the birth-date range uses its own start-age bracket; "more doses" rule only when doses exist | B9 | F05.3, F05.5 |
| EQ11 | Certainly out of age wins over the level-4 ⚪ | B10 | F04.2, F05.11 |
| EQ12 | "Chưa nhập xong" ("Not finished entering") exits by button or when no assessment is `NOT_ENTERED` (per milestone); engine returns the pending diseases | B11 | F03.6 |
| EQ13 | "Không nhớ lịch sử thời nhỏ" ("I don't remember my childhood history") covers only childhood milestones due before the option was chosen | B12 | F04.5 |
| EQ14 | Possible products = catalog incl. retired; off-catalog dose with series complete per the catalog → ✅ estimated, `PRODUCT_NOT_IN_CATALOG` | B13 | F05.3, F05.4 |
| EQ15 | Unified maximum-age cap: last allowed day L / L_k at the older end, smallest L across candidates, applied after the merge; capped dose 🟠 "hạn chót" ("last day"), never 🔴; `SERIES_MAY_NOT_COMPLETE`; out-of-age block extended; F06 sync limited to age-based states | B3, B6 | F05.3, F05.4, F05.4a, F05.4b (new), F06, F08 |
| EQ16 | Candidates disagree on maximum age: `MIXED_PRODUCTS` when every dose has a named product, `CHECK_PRODUCT_NAME` only when some product is unknown | B6 | F05.3, F05.10 |
| EQ17 | Two-end comparison: differences only in distance (block / 🟡 / ✅ on series) are not different results; min-age dates from the later end, max-age caps from the older end; later end capped at today | — (SAD §5.3 step 4) | F05.5 |
| EQ18 | Block name and item labels for "Chưa tới lịch tiêm" ("Not yet scheduled"); pregnant live-vaccine items show "sau sinh — hỏi bác sĩ" ("after delivery — ask a doctor") | — (refines B2) | F05.4a, F05.7 |
| EQ19 | No birth date: only birth-anchored milestones replaced, keeping the gap between milestones; age validation skipped, interval checks kept; `NO_BIRTH_DATE` cases | B8 | F05.5 |
| EQ20 | Level-4 / implied doses: numbered sit at their number, unnumbered have no position; only the predecessor interval is waived; no feasible placement → `DOSE_INVALID`; first-dose stand-in `FIRST_DOSE_DATE_ASSUMED`; always estimated | — (refines B7b) | F04.1, F04.2, F05.10 |
| EQ21 | Eight-layer precedence; certainly out of age wins over history defaults, level-4 ⚪ and (conditionally) dose validity | B10 (fills SAD §5.3 step 10) | F03.6, F04.5, F05.4, F05.11 (new) |
| EQ22 | Auto-exit details: pending computed before suspension / pregnancy; evaluated only after the user saves; no birth date → button only; missing timestamp is invalid input | — (refines B11) | F03.6, F05.1 |
| EQ23 | Two kinds of disease declarations: history (yield to dose records) vs acknowledged (win while active); postpone expiry returns with banner; "chọn không tiêm lúc này" ("choose not now") waits for the re-ask; level-5 cut-off by creation date | — (corrects SAD §5.6 table C) | F03.6, F04.2, F04.6, §5 |
| EQ24 | Periodic boosters: start after the primary series, numbers continue; every-N-months and by-season formulas; season never 🔴; booster-only disease = one-dose series + booster; unknown last dose follows the rule | — | F05.2, F05.4, F05.12 (new), F08, §5 |
| EQ25 | Pregnancy: live products removed from the list; pre-pregnancy rule only adds a note; postpartum note lasts 3 months; `LIVE_VACCINE_BEFORE_PREGNANCY` | — | F05.3, F05.7 |
| EQ26 | Dose valid under the rule on its date or today; next dose uses today's rules; `NO_SERIES_IN_EFFECT`; start age required for several series per (disease, product); optional `catchUpAfterAge` → `CATCH_UP_ASK_DOCTOR`; v1.3 adds the ⚪ `RULE_CHANGE_PENDING` state for a later version of the rules (Appendix D) | — | F05.1, F05.2, F05.10, §5 |
| EQ27 | Wording clarifications: display constants need no citation; tolerance only for validation; any alternative plan validates a dose; same-product is a disease-level rule and the switch warning needs ≥ 2 known products; safest-series explanation lists each series; separate input validation, `INVALID_DATE` | — | F04.3, F05.1, F05.2, F05.3, F05.10, §5 |

Notes:
- EQ3, EQ4 and EQ9 are kept for traceability only: EQ3 and EQ4 are superseded by EQ15, and EQ9 by EQ19.
- EQ21 places "certainly out of age" (layer 5) above the history-status defaults (layer 6), reversing the earlier order "NOT_ENTERED before max age" (SAD v1.0 §5.3 step 7; now SAD §5.3 step 10).
- F13.2 gains the test cases listed for EQ1–EQ25, and two existing cases are reworded ("≥ 1 dose given" for ✅ "Đang theo phác đồ" ("On series"); out-of-age diseases for the 45-year-old adult).

---

## Appendix D — v1.3 changes (2026-12-10, engine clarifications)

The clarifications that engine slices S2–S7 made against v1.2 (SAD §17 items 6–16) and the rulings of the post-S8 issues #53, #56, #62, #63 and #64 (SAD §17 items 15–18 as amended, and the rule set checks of #63), applied by issue #66. Where a later item refines an earlier one, the later item wins.

| # | Change (summary) | Source | Spec sections changed |
|---|---|---|---|
| D1 | A dose date that is out of range, after today, before the date of birth, a level-4 date with a value, or a product the rule set version does not have gives ⚪ for the record's diseases with its own reason, as a data ⚪ (layer 7) | SAD §17 items 6, 7; #13, #14 | F05.1, F05.11 |
| D2 | Estimated dates: an overlap is resolved only when every overlapping dose has a user-entered number; unnumbered level-4 doses fill gaps before any dose is implied; a one-end violation is `DOSE_POSSIBLY_INVALID` even after numbers resolve an overlap; two ends of a birth-date range never differ in dates alone | SAD §17 item 7; #13 | F04.1, F04.2, F05.5, F05.10 |
| D3 | Products: `ALTERNATIVE_PLANS` once per candidate series at the next dose; a product that does not list the disease and an implied dose count as unknown products; retired products' series only as a fallback with no dose given; a retired product is not off-catalog | SAD §17 item 8; #14 | F04.1, F05.3, F11.3 |
| D4 | Start-age brackets: which dose is dose 1, gaps between brackets, ties, no date of birth, the sub-range split with no dose given, when the hint is "Nhập ngày sinh đầy đủ" ("Enter the full date of birth"), implied doses capped at the longest series, what the out-of-age block means with no dose, placing undated doses | SAD §17 item 9; #23 | F04.1, F05.4a, F05.5, F05.10 |
| D5 | Maximum ages: exclusive bounds; when candidates disagree; unknown and named products for the reason; the last bracket's upper bound limits dose 1; undated doses checked at their earliest dates; a series that can never start is rejected, an uncertain one warned | SAD §17 item 10; #15 | F05.2, F05.3, F05.4b, F05.5, F05.10 |
| D6 | Cap: L_k from the remaining doses' earliest dates; limits from the older end at every evaluated date; a dose that can no longer complete the series is capped at its last day and never 🔴; each candidate out by its own limits; plans past their limit dropped; ⚪ `OUT_OF_AGE_UNCERTAIN` when out of age only from later possible dose dates | SAD §17 item 11; #28 | F05.4a, F05.4b, F05.5, F05.11 |
| D7 | Accessibility target WCAG 2.2 level AA; color is never the only signal | SAD §17 item 12 | §3.1 |
| D8 | Validity windows are half-open; the rule in effect on a dose date; the next dose is checked against later versions of the rules that start by its overdue date, with the new ⚪ `RULE_CHANGE_PENDING`; with no dose given the cap reads only the candidates of listed products; catch-up replaces any scheduled next dose and is judged on F, the later of today and the earliest allowed date; tolerance in days or weeks; `NO_SERIES_IN_EFFECT` even after a completed series has ended | SAD §17 item 13; #29, #36; Q124 (a), Q142 | F05.1, F05.2, F05.3, F05.4b, F05.5, F05.10, F05.11, Appendix C (EQ26) |
| D9 | History status: its time is a calendar day and "before" is strict; option 2 needs the time; adult means at least 18 at the latest date of birth; option 2 skips adult-stage series and diseases with records or declarations; a series suspension covers only its own items; information-only is a property of the disease | SAD §17 item 14; #16 | F03.6, F04.5, F05.1, F05.2, F11.8, §5 |
| D10 | Additional doses: a possibly additional dose is evaluated both ways, ⚪ `DOSE_POSSIBLY_EXTRA` when the results differ; boosters: the "every N months" due date is never before the earliest date, seasonal target window, no products, no catch-up or maximum-age conclusions, one booster rule a day, an unknown history counts only for a certain adult; scope of a rule suspension; "Đã có miễn dịch" ("Already immune") blocked whatever the rule's window | SAD §17 item 15; #17, #56; Q132 (a) | F04.3, F04.6, F05.2, F05.12, F11.8 |
| D11 | Pregnancy: the flag counts as on up to the delivery date; RSV is record-only outside pregnancy; the live-vaccine item; dates computed without live series while pregnant; "sau sinh — hỏi bác sĩ" ("after delivery — ask a doctor") per date of birth, reason `POSTPARTUM_ASK_DOCTOR`, ending on a dose certainly after delivery; the `LIVE_VACCINE_BEFORE_PREGNANCY` window runs up to today; the before-pregnancy note only with a next dose; the engine does not read sex | SAD §17 item 16; #18, #64; Q134 (a), Q138 (a) | F05.2, F05.6, F05.7, F05.8 |
| D12 | A series suspension also covers the items checked against it as a later version and the birth-date sub-ranges it produced; "due before" holds under any version checked; two ⚪ with the same blocking reasons agree | SAD §17 item 17; #53 | F03.6, F05.5, F11.8 |
| D13 | A declaration of a disease the version does not have, and a stored "Đã có miễn dịch" ("Already immune") on a disease that gains a booster rule, are ignored; a flag date after today is read as today (replaced in v1.7, Appendix H) | SAD §17 item 18; #62 | F05.7, F05.12, F11.5 |
| D14 | Rule set validation: a booster rule outside its series' window is rejected; series and rules on information-only diseases are rejected, "considered during pregnancy" is allowed on an information-only disease; warnings for bounded rules, dose-1 dates past a bracket and a before-pregnancy rule with no live product (the first two interim at v1.3, authoring hints since v1.4, Appendix E); the admin messages | #63; Q135 (a), Q137, Q139 (a), Q141 | F05.2, F11.4 |

Notes:
- D9's Defaults and D10's adult condition for an unknown history narrow the v1.2 text; the owner confirms or overrules each in the review of issue #66, and an overruled one becomes its own engine issue.
- Known gaps at v1.3, both closed in v1.4 (Appendix E): with no dose given, a shown dose-1 date could lie in another start-age bracket with a stricter maximum age (Q121, #46), and a booster, additional-dose or same-product rule was judged on today's version only (#61). The rule set warnings of D14 guarded both and stay as authoring hints.
- The final Vietnamese wording of `INFO_ONLY` and `DECLARED_UNKNOWN` is left to the work that renders reason text.
- Every v1.3 change above this appendix was made inside an existing line, so lines 1–596 keep their v1.2 numbers: engine code and tests cite F13.2 and other lines by number.

---

## Appendix E — v1.4 changes (2026-12-10, engine fixes #46 and #61)

The behavior that engine fixes #46 (PR #78) and #61 (PR #79) added to v1.3: SAD §17 item 19, and SAD §5.3 step 7 "Brackets above" for #46.

| # | Change (summary) | Source | Spec sections changed |
|---|---|---|---|
| E1 | When the next dose is dose 1, a dose given on or after the chosen start-age bracket's upper bound is judged by a bracket above, so dose 1's last allowed day also stays within the maximum ages of the brackets above that can still judge it; a dose-1 date that such a bracket rejects is never shown, and the dates are capped instead | SAD §5.2 `startAge`, §5.3 step 7 "Brackets above"; #46; Q146, Q148 | F05.4b |
| E2 | A periodic booster is checked against each later version of the disease's rules that starts on or before its overdue date: a different dose number or date gives ⚪ `RULE_CHANGE_PENDING`; a booster shown as due after an unknown history needs every such version to treat it as due with the same dose number and overdue date, otherwise the item stays ⚪ because of the history | SAD §17 item 19, §5.3 steps 7 and 8; #61; Q155, Q156 | F05.1, F05.12 |
| E3 | Allowed additional dose and same-product rules apply to a dose when they are in effect on its date or today: a rule that has ended still sets aside the doses given while it was in effect; a dose whose date range lies only partly within the dates of a rule not in effect today is possibly additional; a later version whose additional-dose rules sort the doses differently gives ⚪ `RULE_CHANGE_PENDING` | SAD §17 item 19, §5.3 steps 2, 5 and 7; #61; Q152 | F05.1, F05.2 |
| E4 | The rule set warnings `RULE_VALIDITY_BOUNDED` and `DUE_PAST_BRACKET_MAX` stay, with their admin messages (F11.4), as authoring hints rather than interim guards; D14 and the known-gaps note of Appendix D point here | SAD §5.2 validation table, §17 item 19; #63; Q147, Q154 | F05.2, Appendix D |

Notes:
- A booster rule's `afterSeries` names one series and does not follow its successors (Q153); the rule set check `AFTER_SERIES_NOT_IN_EFFECT` (F05.2) already ends a booster rule with its series, so no spec text changes for it.
- No Vietnamese UI or admin string changed: the new ⚪ cases reuse "khuyến cáo sắp thay đổi — hỏi bác sĩ" ("the recommendation is about to change — ask a doctor") and "Bổ sung ngày tiêm, tên vaccine của mũi này hoặc ngày sinh để tính lịch" ("Add this dose's date or vaccine name, or the date of birth, to work out the schedule"), and the F11.4 messages are unchanged.
- Every v1.4 change above this appendix was made inside an existing line, so the English file keeps its v1.3 line numbers up to line 845 and the Vietnamese copy up to line 847: engine code and tests cite lines by number.

## Appendix F — v1.5 changes (2026-12-17, engine fixes and profile consent)

This appendix records engine fixes since v1.4 and profile rules for province and adult-profile consent.

| # | Change (summary) | Source | Spec sections changed |
|---|---|---|---|
| F1 | Profile creation and editing omit province and keep the local availability notice for TCMR vaccines in gradual rollout | Spec Appendix A; #115 | F03.1 |
| F2 | Adult-profile consent uses 18 today from the earliest possible birth date, or an unknown birth date, on creation and on a birth-date change without an existing grant. The quick button still uses 18 today from the latest possible birth date | #106, #115 | F03.5, F03.6 |
| F3 | Automatic exit from "Chưa nhập xong" ("Not finished entering") checks both readings of a possibly additional dose. A series that produced an agreeing set-aside reading is also subject to suspension | #81, PR #88 | F03.6, F11.8 |
| F4 | Suspension sees the rules and series used in later booster checks, including after an unknown history, and unchanged series re-issued within the shown dates. A later childhood-stage series can make a milestone count as childhood | #82, PR #89 | F04.5, F11.8 |
| F5 | The no-dose out-of-age rule sets aside certainly additional records and checks for a later bracket that can still take a first dose. Where such a bracket prevents certainty, the full birth-date hint applies even with a day-precise birth date. The birth-range comparison checks older dates' last allowed days | #84, PR #91 | F05.4a, F05.4b, F05.5 |
| F6 | Reject an additional-dose rule that can set aside a dose of a product the series still offers at that age | #85, PR #92 | F05.2, F11.4 |
| F7 | Reject a first-dose minimum age above the start-age bracket's reach | #95, PR #98 | F05.2, F11.4 |
| F8 | The no-dose birth-range comparison checks age limits under the rules in effect on the shown date and checks whether an older possible birth date loses a shown product's bracket | #96, PR #99 | F05.5 |
| F9 | Suspension sees an additional-dose rule that set a dose aside or made one possibly additional during a later-version check | #97, PR #100 | F11.8 |

F11.4 adds the two Vietnamese admin messages for the new validation errors. The other cases reuse the existing messages and English glosses.

## Appendix G — Changes in v1.6

| Change | Basis | Sections |
|---|---|---|
| Store one declaration per profile and disease. Preserve the creation time when the kind stays the same. The date for "Hoãn đến [ngày]" ("Postpone until [date]") must be after today | #120 | F04.6, §5 |
| Validate the estimated delivery date on save and record the flag date on the server. Clearing the flag removes its derived notes | #120 | F05.7, §5 |
| Add the re-ask and reconfirmation dates with the reminders feature | #120 | §5 |

## Appendix H — Changes in v1.7

| Change | Basis | Sections |
|---|---|---|
| The look-back of `LIVE_VACCINE_BEFORE_PREGNANCY` counts from the earliest of the flag date, the estimated delivery date - 10 months and today, so turning the flag on late never hides a live vaccine given around the start of the pregnancy | #117 | F05.2, F05.7 |

## Appendix I — Changes in v1.8

| Change | Basis | Sections |
|---|---|---|
| "Tải dữ liệu của tôi" ("Download my data") gives a file with every profile and its vaccination history that VaxBook can open again, with no email, consent records, reminder settings or disclaimer acceptance. The "Tải về trước" ("Download first") button gives the same file, also when one profile is being deleted | #131 | F01.7 |

## Appendix J — Changes in v1.9

| Change | Basis | Sections |
|---|---|---|
| The home page shows the name VaxBook, one sentence on what VaxBook does and that the information is for reference only. It has no buttons yet | #134 | F02 |
| Light theme only in the MVP, with a blue-teal main color and the Be Vietnam Pro font served by the app | #134 | §3.1 |
| Browser floor: Safari and iOS 16.4, Chrome and Edge 111, Firefox 128. An older browser gets a message instead of a blank page. A page without JavaScript says it needs it. An unknown address has a not-found page | #134 | §3.1 |

## Appendix K — Changes in v1.10

| Change | Basis | Sections |
|---|---|---|
| The guest storage notice is always visible on step 1 and on the list of profiles, with no close button. The delete-all button is on that list until there is a settings page. Texts for its dialog and for storage failures | #144 | F01.2 |
| Texts for the dialog that deletes a guest profile. "Tải về trước" ("Download first") comes with the data file, before the guest web is offered to real users | #144 | F01.4 |
| The home page has the start button. Step 1 needs at least one choice, both give the "Me" form and then the family form, and the answer is not stored. Profiles and history can be entered before the disclaimer tick | #144 | F02 |
| A birth date wholly after today, or outside 1900 to 2199, is refused. Error texts of the profile form | #144 | F03.1 |
| At most one "Me" profile on the device too | #144 | F03.2 |
| Until the recommendations page exists, the app lands on the list of profiles | #144 | F03.4 |
| A guest is not asked for the adult-profile confirmation; it is asked at the transfer to an account | #144 | F03.5 |
| The edit form offers "Tôi đã nhập xong" ("I have finished entering") only when it is the stored status | #144 | F03.6 |

## Appendix L — Changes in v1.11

| Change | Basis | Sections |
|---|---|---|
| The profile and dose forms tell the same storage failures. The dialogs that delete a dose work as the other delete dialogs, and have no "Tải về trước" ("Download first") | #145 | F01.2, F01.4 |
| The list of profiles shows the number of doses of each profile and links to its vaccination history | #145 | F03.4 |
| For a guest, "Tôi đã nhập xong" ("I have finished entering") is a button on the history page, only in "Chưa nhập xong" ("Not finished entering"). The automatic exit comes with the recommendations page | #145 | F03.6 |
| The history page and the dose form: fields, list order, how dates show. The vaccine is free text until the catalog can be chosen, a dose number is shown only where the user entered it, and the place is free text with suggestions, so "khác" ("other") is no longer a choice | #145 | F04.1 |
| Disease names come from the rule set: what shows while it loads, when it cannot be loaded, and for a disease it no longer has | #145 | F04.1 |
| The wording of the four precisions of a dose date. Level 5 comes with declarations | #145 | F04.2 |
| Error texts of the dose form, the delete dialog and the status texts. A birth date change may leave a stored dose before birth. The save warnings come with the recommendations page | #145 | F04.4 |

## Appendix M — Changes in v1.12

| Change | Basis | Sections |
|---|---|---|
| The pregnancy and profile forms tell the same storage failures | #148 | F01.2 |
| The pregnancy flags are set on a page of their own, not on the profile form. The link to it is hidden for a Male profile and for a child certainly under 10, and always shown when a status is stored | #148 | F03.1, F05.6 |
| The page "Mang thai" ("Pregnancy"): its choices, the due date, its error texts, what a save keeps and where the app goes afterwards | #148 | F05.7 |
| For a guest the device checks the due date and writes the flag date by the same rules as the server | #148 | F05.7 |
| A double click on "Lưu" ("Save") does not open a delete dialog on the page that follows | #148 | F01.4 |

## Appendix N — Changes in v1.13

| Change | Basis | Sections |
|---|---|---|
| One table of the texts of a recommendation: the groups and their headings, the lines for dates, products and labels, and the text and place of each reason code. It holds new sentences with medical content, which go to the review before launch | #149 | F05.13 (new), §9 |
| A reason about one dose names that dose. New wording for a possibly invalid dose, the safest-series explanation, doses whose schedule is unclear and a vaccine name not matched with the catalog. Level 5 has its sentence | #149 | F04.2, F05.1, F05.2, F05.3, F05.10, F11.3 |
| Until the quick buttons exist, an adult's ⚪ item reads "Chưa nhập — kiểm tra sổ tiêm" ("Not entered — check the vaccination record"). The user is told when earlier doses are counted without a record. The estimate label follows the engine's `estimated` | #149 | F03.6, F04.1, F04.2 |
| A finished series with a far-off booster reads "Mũi nhắc lại dự kiến MM/YYYY" ("Booster expected MM/YYYY"). A booster on an assumed basic series says so, and one with no known date shows no due date | #149 | F05.4, F05.12 |
| Alternative plans are named without months. "Hiện đã có thể tiêm" ("may already be given now") replaces the earliest month, and never while pregnant. A block with a live-vaccine note is open. "Chỉ lưu trữ" ("Record only") also lists a disease without a dose. A last day shows its year, and a series that may not be completed has its own text | #149 | F05.4a, F05.4b |
| With an imprecise date of birth the words are weaker, and the hint names the age limit | #149 | F05.5 |
| The full live-vaccine sentence replaces "hỏi bác sĩ" ("ask a doctor"). While pregnant the after-delivery note replaces every date of an item, and an item with no listed vaccine asks whether it may be used | #149 | F05.7 |
| A suspended item shows the suspension and the live-vaccine note only | #149 | F05.11 |

## Appendix O — Changes in v1.14

| Change | Basis | Sections |
|---|---|---|
| The text when a tab with an old version blocks the data. "Xoá toàn bộ" ("Delete all") removes the disclaimer acceptance too. The recommendations page is the one page that changes because of another tab | #150 | F01.2 |
| A guest's disclaimer shows in place of the advice: its texts, and one tick per device | #150 | F02 |
| The list of profiles and the history page link to the recommendations. The app lands on the list until the family overview exists | #150 | F03.4, F04.1 |
| The recommendations page says when a profile is in "Chưa nhập xong" ("Not finished entering"). The button stays the only way out until the automatic exit exists | #150 | F03.6 |
| It says when a disease of a dose record is no longer in the catalog. A save gives no warnings until the save warnings exist | #150 | F04.1, F04.4 |
| While the rule set has no sources, the standard line has no "Nguồn: …", and no update date or TCMR label shows. No real rule set is served before it has all three | #150 | F05.4a, F10.1 |
| With no birth date there is no age schedule table until F06 exists, and no "áp dụng cho nữ" ("applies to females") note until the rule set says which disease depends on sex | #150 | F05.5, F05.6 |
| Four pregnancy lines and who sees them. "Lưu" ("Save") and "Huỷ" ("Cancel") on the pregnancy page lead to the recommendations | #150 | F05.6, F05.7 |
| The advice is worked out again on a new day and when the page becomes visible, and the page says when the rule set is from an earlier day | #150 | F05.9 |
| The recommendations page: its address, order, lines and failures. Its wording goes to the review before launch | #150 | F05.14 (new), §9 |

## Appendix P — Changes in v1.15

| Change | Basis | Sections |
|---|---|---|
| A guest records, changes and deletes the declaration of one disease on a page of its own, with its texts. It needs no disclaimer tick | #155 | F01.2, F02.2, F03.6, F04.2, F04.6 |
| The line about "Chưa nhập xong" ("Not finished entering") on the recommendations page no longer says that a missing dose shows only as "Chưa nhập" ("Not entered"): with "Chưa tiêm mũi nào" ("Not vaccinated with any dose yet") recorded it can show as overdue | #155 | F03.6 |
| Which choices a disease has: none for an information-only disease, no "Đã có miễn dịch" ("Already immune") with a booster rule, no history record beside a dose record. A stored record is always shown and can be deleted | #155 | F04.6 |
| One record per disease, its day, the date of a postponement, and a new history record refused when another tab has added a dose | #155 | F04.6 |
| Until F08.1 exists nobody is reminded or asked again, and the form says so | #155 | F04.6 |
| A "chưa rõ" ("unknown") record can also hide the later doses of a disease without a dose | #155 | F04.2 |
| What an item says about a stored record. In "Đã ghi nhận" ("Recorded") it says when the age may have passed or has a limit, and about a pregnancy, planned or current. The level-5 sentence has a form for a pregnancy | #155 | F05.4a, F05.13 |
| Each item links to the page, a suspended one included, and the records of a disease no longer in the catalog are listed. The new wording goes to the review before launch | #155 | F05.11, F05.14, §9 |

## Appendix Q — Changes in v1.16

| Change | Basis | Sections |
|---|---|---|
| An adult answers "Bạn đã từng tiêm chưa?" ("Have you ever been vaccinated?") for a disease with one tap on the recommendations page. Which items ask, whom the question addresses, and the names of the buttons. The sentence about the time before the buttons is gone | #156 | F03.6, F05.13, F05.14 |
| What each button stores and how it is undone. No confirmation, no pressed state, one disease at a time. What becomes of an ended postponement | #156 | F03.6, F04.2, F04.6 |
| An answer is stored only while its question stands, the same answer again is a success, and how a failure is told | #156 | F03.6 |
| After an answer: the focus, the block that opens, the status line, and no second answer or tap while the items move. The new wording goes to the review before launch | #156 | F05.14, §9 |

## Appendix R — Changes in v1.17

| Change | Basis | Sections |
|---|---|---|
| After a dose is saved, the status line warns when its interval, age or number looks wrong, with the lines of the recommendations page. The dose is stored first. The sentence about the time before the warnings is gone | #157 | F04.4 |
| A save of a dose, or of a history record, can take a profile out of "Chưa nhập xong" ("Not finished entering"). Four conditions decide, no longer the engine's list of pending diseases alone, and an acknowledged record no longer counts towards it. The button stays, and is no longer the only way out. After a quick answer the page then goes to its top, where the message is. The new wording goes to the review before launch | #157 | F03.6, F04.6, F05.14, §9 |
| No warning and no exit before the disclaimer tick or without an engine loaded for today. The dose form and the page for one disease start the engine after the tick | #157 | F02.2, F03.6, F04.4, F05.14 |
| The history page links to "Sửa hồ sơ" ("Edit profile"). A second submit during a save is ignored, and the page takes no tap for half a second after "Tôi đã nhập xong" ("I have finished entering") | #157 | F03.6, F04.1, F04.4 |

## Appendix S — Changes in v1.18

| Change | Basis | Sections |
|---|---|---|
| The live-vaccine note can count a dose whose product does not list the disease or is absent from the snapshot. A record with a date problem still cannot count. The note only adds a reason | #162 | F05.7 |

## Appendix T — Changes in v1.19

| Change | Basis | Sections |
|---|---|---|
| A guest can choose a catalog vaccine, type a name or leave it unknown. The choice ticks diseases and the user can change the ticks. The new wording goes to the review before launch | #163 | F04.1, §9 |
| A saved retired product or missing ID can be kept on its own dose. History labels it, and advice uses known vaccine names to tell same-date doses apart | #163 | F04.1, F05.13, F11.3 |
| The warning reasons stay the same. Changing a vaccine name can change a warning line | #163 | F04.4 |

## Appendix U — Changes in v1.20

| Change | Basis | Sections |
|---|---|---|
| A checked information-only disease has a standing notice. The checkbox describes it, and a hand tick or vaccine choice announces any newly shown notices together | #164 | F04.1, ACCESSIBILITY.md |
| After each dose save, including a note-only edit, the confirmation carries the notice for the saved information-only diseases that the rule set identifies, ahead of any warnings or automatic exit message | #164 | F04.4 |

## Appendix V — Changes in v1.21

| Change | Basis | Sections |
|---|---|---|
| Guests can download the data file from the list of profiles and from the dialogs that delete a profile or all data. The guest web needs file opening before it is offered to real users | #171 | F01.2, F01.4 |
| The app announces how the download action ended and keeps the current page and guest data in place | #171 | F01.7, SAD §6.3, ACCESSIBILITY.md |

## Appendix W — Changes in v1.22

| Change | Basis | Section |
|---|---|---|
| Guests can open a data file from step 1 or the profile list. The device keeps existing profiles and reports what it added or kept | #172 | F01.4, F01.7, F02 |
| The device keeps at most one self profile when opening a file and asks whose profile it is when needed | #172 | F03.2, SAD §6.3, ACCESSIBILITY.md |
