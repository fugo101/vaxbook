import { useState } from "react";
import { useActionData } from "react-router";
import type { FileOwner } from "../../guest";
import { Choice } from "../choice";
import { ErrorText } from "../error-text";
import { Page } from "../page";
import {
  type Feedback,
  fileField,
  ownerField,
  selectionField,
  shownField,
} from "./open-data-file-action";
import { SaveForm } from "./save-form";

export { action } from "./open-data-file-action";

export const openDataFilePath = "/mo-tep";
export const openDataFileTitle = "Mở tệp dữ liệu";

const limit = 20 * 1024 * 1024;
const owners: Record<FileOwner, string> = { mine: "Của tôi", someoneElse: "Của người khác" };

const multipart = { action: openDataFilePath, body };

/** Reads before the router builds the request, using an ASCII name for WebKit. */
async function body(form: HTMLFormElement) {
  const input = form.elements.namedItem(fileField);
  const selected = input instanceof HTMLInputElement ? input.files?.[0] : undefined;
  const payload = new FormData(form);
  payload.delete(fileField);
  if (selected) {
    let bytes = new ArrayBuffer(0);
    try {
      if (selected.size <= limit) bytes = await selected.arrayBuffer();
    } catch {
      // A file that disappeared after it was chosen gets the usual file error.
    }
    payload.set(fileField, new File([bytes], "data.json"));
  }
  return payload;
}

/** Opens a file as guest data (spec F01.7, F03.2). */
export function Component() {
  const [selection, setSelection] = useState(0);
  const actionData = useActionData<Feedback>();
  const feedback = actionData?.selection === String(selection) ? actionData : undefined;
  const { file, owner } = feedback?.errors ?? {};
  return (
    <Page title={openDataFileTitle}>
      <p id="data-file-hint" className="mt-6">
        Các hồ sơ trong tệp sẽ được thêm vào thiết bị này. Hồ sơ đã có trên thiết bị được giữ
        nguyên.
      </p>
      <SaveForm
        cancel="/ho-so"
        label="Mở tệp"
        layout={feedback?.question ? "question" : "file"}
        multipart={multipart}
      >
        <input type="hidden" name={selectionField} value={selection} />
        <div>
          <label htmlFor={fileField} className="font-bold">
            Tệp đã tải về từ VaxBook
          </label>
          {file && <ErrorText id="data-file-error">{file}</ErrorText>}
          <input
            id={fileField}
            name={fileField}
            type="file"
            aria-describedby={file ? "data-file-hint data-file-error" : "data-file-hint"}
            aria-invalid={file ? true : undefined}
            onChange={() => setSelection((previous) => previous + 1)}
            className="field mt-2 w-full"
          />
        </div>
        {feedback?.question && (
          <fieldset
            role="radiogroup"
            aria-invalid={owner ? true : undefined}
            aria-describedby={owner && "file-owner-error"}
          >
            <legend className="font-bold">
              Hồ sơ “Tôi” trong tệp là của bạn hay của người khác?
            </legend>
            {owner && <ErrorText id="file-owner-error">{owner}</ErrorText>}
            {Object.entries(owners).map(([value, label]) => (
              <Choice
                key={value}
                type="radio"
                name={ownerField}
                value={value}
                data-wrong={value === "mine" && feedback.newQuestion ? true : undefined}
              >
                {label}
              </Choice>
            ))}
            <input type="hidden" name={shownField} value="" />
          </fieldset>
        )}
      </SaveForm>
    </Page>
  );
}
