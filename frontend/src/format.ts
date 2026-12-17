export function formatVND(amount: number): string {
  return "₫" + amount.toLocaleString("en-US");
}
