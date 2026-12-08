import { expect, test } from "bun:test"
import { formatUsedTotal } from "./used-total"

const gb = 1024 ** 3

test("used and total share the unit of the total", () => {
	expect(formatUsedTotal([8.2 * gb, 16 * gb])).toBe("8.2/16 GB")
	expect(formatUsedTotal([0.5 * gb, 2 * gb])).toBe("0.5/2 GB")
	expect(formatUsedTotal([512 * 1024 ** 2, 15.6 * gb])).toBe("0.5/15.6 GB")
})

test("large values drop decimals and switch to TB", () => {
	expect(formatUsedTotal([123.4 * gb, 476.9 * gb])).toBe("123/477 GB")
	expect(formatUsedTotal([1.2 * 1024 * gb, 3.6 * 1024 * gb])).toBe("1.2/3.6 TB")
})

test("uses the provided number formatter", () => {
	expect(formatUsedTotal([8.2 * gb, 16 * gb], (n, d) => n.toFixed(d).replace(".", ","))).toBe("8,2/16 GB")
})
