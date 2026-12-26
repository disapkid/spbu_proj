export const documentExtensions = [".jpg", ".jpeg", ".png", ".pdf", ".doc", ".docx"] as const;
export const maxDocumentBytes = 10 * 1024 * 1024;
export const maxTotalBytes = 25 * 1024 * 1024;

export function isWebLink(value: string): boolean {
  if (!/^https?:\/\/[^/?#]/i.test(value) || /[\s\\\x00-\x1f\x7f]|%(?![\da-f]{2})/i.test(value)) return false;
  try {
    const { hostname } = new URL(value);
    const authority = value.slice(value.indexOf("//") + 2).split(/[/?#]/, 1)[0];
    const original = authority.slice(authority.lastIndexOf("@") + 1).replace(/:\d*$/, "");
    // Go rejects percent-encoded ASCII in a host. URL silently decodes it.
    if (/%[0-7][\da-f]/i.test(original)) return false;
    // URL expands shortened and hexadecimal IPv4. The API requires four decimal octets.
    if (/^\d+(\.\d+){3}$/.test(hostname)) {
      return original.replace(/\.$/, "") === hostname;
    }
    return Boolean(hostname);
  } catch {
    return false;
  }
}

export function isRegistrationNumber(value: string): boolean {
  return /^[0-9.-]{3,}$/.test(value) && /[0-9]/.test(value);
}

export function isEvidenceLink(value: string): boolean {
  return isRegistrationNumber(value) || isWebLink(value);
}

export function evidenceLinks(links: readonly string[]): string[] {
  return links.map(value => value.trim()).filter(Boolean);
}
