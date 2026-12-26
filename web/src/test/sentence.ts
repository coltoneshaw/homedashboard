/**
A matcher for a line of text a tile builds from parts (a `Figure` inside words):
the element whose whole text is the sentence and no part of it alone. Use it as
`screen.getByText(sentence('3 to approve'))`.
*/
export function sentence(text: string) {
  return (_content: string, element: Element | null): boolean => {
    return (
      element?.textContent === text &&
      [...element.children].every((child) => child.textContent !== text)
    );
  };
}
