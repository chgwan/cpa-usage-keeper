export function isWildcardModelPattern(pattern: string): boolean {
  return pattern.includes('*') || pattern.includes('?');
}

// Mirrors key-model-access wildcardMatch: '*' matches any chars including '/', '?' matches 1 char, case-sensitive.
export function modelPatternMatches(pattern: string, model: string): boolean {
  const escaped = pattern.replace(/[.+^${}()|[\]\\]/g, '\\$&').replace(/\*/g, '.*').replace(/\?/g, '.');
  try {
    return new RegExp(`^${escaped}$`).test(model);
  } catch {
    return false;
  }
}
