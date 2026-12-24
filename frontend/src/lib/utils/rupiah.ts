const f = new Intl.NumberFormat('id-ID');
/** 1500000 -> "Rp 1.500.000" (negatif: "-Rp 150.000"). */
export const rupiah = (n: number): string => (n < 0 ? '-' : '') + 'Rp ' + f.format(Math.abs(n));
