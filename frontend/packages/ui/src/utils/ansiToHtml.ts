import {
  parseAnsiSequences,
  createColorPalette,
  type DecorationType,
  type Color,
} from 'ansi-sequence-parser'

const palette = createColorPalette()

/**
 * Decoration style mapping from ANSI to CSS.
 */
const decorationMap: Record<DecorationType, string> = {
  bold: 'font-weight: bold',
  dim: 'opacity: 0.7',
  italic: 'font-style: italic',
  underline: 'text-decoration: underline',
  reverse: '',
  hidden: 'visibility: hidden',
  strikethrough: 'text-decoration: line-through',
  overline: 'text-decoration: overline',
}

/**
 * Escapes HTML special characters in a string.
 */
function escapeHtml(text: string): string {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
}

/**
 * Gets the CSS color value from a Color object.
 * Supports named colors, 256-color palette, and 24-bit RGB.
 */
function getColorValue(color: Color): string {
  return palette.value(color)
}

/**
 * Converts ANSI escape sequences to styled HTML.
 *
 * Parses text containing ANSI escape codes and converts them to
 * HTML spans with inline styles. Supports:
 * - Foreground and background colors (16 named, 256 palette, 24-bit RGB)
 * - Decoration styles: bold, dim, italic, underline, strikethrough
 * - HTML special character escaping
 * - Newline conversion to <br> tags
 *
 * @param input - String containing ANSI escape sequences
 * @returns HTML string with styled spans
 *
 * @example
 * ```ts
 * // Basic text with color
 * ansiToHtml('\x1b[31mRed text\x1b[0m')
 * // Returns: '<span style="color: #cd0000">Red text</span>'
 *
 * // Bold and underlined
 * ansiToHtml('\x1b[1;4mBold underline\x1b[0m')
 * // Returns: '<span style="font-weight: bold; text-decoration: underline">Bold underline</span>'
 * ```
 */
export function ansiToHtml(input: string): string {
  const tokens = parseAnsiSequences(input)

  return tokens
    .map((token) => {
      const styles: string[] = []

      // Apply foreground color
      if (token.foreground) {
        styles.push(`color: ${getColorValue(token.foreground)}`)
      }

      // Apply background color
      if (token.background) {
        styles.push(`background-color: ${getColorValue(token.background)}`)
      }

      // Apply decoration styles
      for (const decoration of token.decorations) {
        const cssStyle = decorationMap[decoration]
        if (cssStyle) {
          styles.push(cssStyle)
        }
      }

      // Escape HTML and convert newlines
      const escapedValue = escapeHtml(token.value).replace(/\n/g, '<br>')

      // Wrap in span if there are styles, otherwise return plain text
      if (styles.length > 0) {
        return `<span style="${styles.join('; ')}">${escapedValue}</span>`
      }

      return escapedValue
    })
    .join('')
}
