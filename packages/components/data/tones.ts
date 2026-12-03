export const tones = {
  gray: 'bg-[#f2f3f5] text-[#4b5563]',
  orange: 'bg-[#fff1e6] text-[#c2410c]',
  blue: 'bg-[#eaf0ff] text-[#1d4ed8]',
  green: 'bg-[#e8f6ee] text-[#15803d]',
  red: 'bg-[#fdecec] text-[#c81e1e]',
}

export type Tone = keyof typeof tones

export const tint = (name: string) => `var(--chart-${([...name].reduce((sum, character) => sum + (character.codePointAt(0) ?? 0), 0) % 5) + 1})`
