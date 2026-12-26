export function renderDocument(
  filename: string, read: () => Promise<Blob>, showToast: (message: string) => void,
): HTMLLIElement {
  const item = document.createElement("li");
  const row = document.createElement("div");
  row.className = "document-row";
  const name = document.createElement("span");
  name.textContent = filename;
  const download = document.createElement("button");
  download.type = "button";
  download.className = "filter-chip";
  download.textContent = "Скачать";
  download.setAttribute("aria-label", `Скачать ${filename}`);
  download.addEventListener("click", async () => {
    download.disabled = true;
    download.textContent = "Скачиваем…";
    try {
      const file = await read();
      const url = URL.createObjectURL(file);
      const link = document.createElement("a");
      link.href = url;
      link.download = filename;
      document.body.append(link);
      link.click();
      link.remove();
      window.setTimeout(() => URL.revokeObjectURL(url), 1000);
    } catch (error) {
      showToast(error instanceof Error ? error.message : "Не удалось скачать файл.");
    } finally {
      download.disabled = false;
      download.textContent = "Скачать";
    }
  });
  row.append(name, download);
  item.append(row);
  return item;
}
