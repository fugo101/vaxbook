import { redirect } from "react-router";
import { makeDataFile } from "../../guest";
import { downloadFailure, failed } from "../store-failure";

export const dataFilePath = "/tai-du-lieu";
export const loader = () => redirect("/ho-so");

export async function action() {
  let file: Awaited<ReturnType<typeof makeDataFile>>;
  try {
    file = await makeDataFile();
  } catch (error) {
    return failed(error, downloadFailure);
  }
  const url = URL.createObjectURL(new Blob([file.text], { type: "application/json" }));
  const link = document.createElement("a");
  link.href = url;
  link.download = file.name;
  link.hidden = true;
  document.body.append(link);
  link.click();
  link.remove();
  // An early revoke can stop the download on iOS.
  setTimeout(() => URL.revokeObjectURL(url), 60_000);
  return { name: file.name };
}
