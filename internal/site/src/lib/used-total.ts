const units = ["B", "KB", "MB", "GB", "TB"]

/**
 * Formats [used, total] bytes as "8.2/16 GB", scaling both values to the unit of the total
 * (same 1024-based thresholds as formatBytes). `format` renders a number with a fixed digit count.
 */
export function formatUsedTotal(
	[used, total]: [number, number],
	format: (n: number, digits: number) => string = (n, digits) => n.toFixed(digits)
) {
	let exp = 0
	while (exp < units.length - 1 && total >= 1000 * 1024 ** exp) {
		exp++
	}
	const divisor = 1024 ** exp
	const fmt = (n: number) => {
		const rounded = Math.round((n / divisor) * 10) / 10
		return format(rounded, rounded >= 100 || Number.isInteger(rounded) ? 0 : 1)
	}
	return `${fmt(used)}/${fmt(total)} ${units[exp]}`
}
