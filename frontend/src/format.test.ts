import { formatVND } from "./format";

test("formats zero", () => {
  expect(formatVND(0)).toBe("₫0");
});

test("groups thousands", () => {
  expect(formatVND(45250000)).toBe("₫45,250,000");
});
