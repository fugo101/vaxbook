import { type ActionFunctionArgs, data, replace } from "react-router";
import { deleteAll } from "../../guest";
import { announce } from "../status";
import { deleteFailure, failed } from "../store-failure";

export const deleteAllField = "deleteAll";

/** Deletes everything, the only thing the list page changes. */
export async function action({ request }: Pick<ActionFunctionArgs, "request">) {
  const form = await request.formData().catch(() => null);
  if (!form?.has(deleteAllField)) return data(null, { status: 400 });
  try {
    await deleteAll();
  } catch (error) {
    return failed(error, deleteFailure);
  }
  announce("Đã xoá toàn bộ dữ liệu trên thiết bị này.");
  return replace("/");
}
