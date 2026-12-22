// Safari on iPad zooms on quick taps and pinches despite touch-action and the viewport tag.
export function blockPageZoom() {
  const block = (event: Event) => {
    const inMenu = event.target instanceof Element && event.target.closest('button, input')
    if (!inMenu && event.cancelable) event.preventDefault()
  }
  for (const type of ['touchstart', 'touchmove', 'touchend', 'dblclick']) {
    document.addEventListener(type, block, { passive: false })
  }
  for (const type of ['gesturestart', 'gesturechange']) {
    document.addEventListener(type, (event) => event.preventDefault(), { passive: false })
  }
}
