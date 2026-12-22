const find = <T extends HTMLElement>(id: string) => document.getElementById(id) as T

export interface MenuActions { practice(): void; online(query: string): void; leave(): void }

export function createMenu(actions: MenuActions) {
  const menu = find('menu')
  const notice = find('notice')
  const code = find<HTMLInputElement>('code')
  const room = find('room')

  const start = (action: () => void) => () => {
    notice.textContent = ''
    menu.hidden = true
    action()
  }
  const onClick = (id: string, action: () => void) => find(id).addEventListener('click', action)

  onClick('practice', start(actions.practice))
  onClick('quick1', start(() => actions.online('mode=1v1')))
  onClick('quick2', start(() => actions.online('mode=2v2')))
  onClick('host', start(() => actions.online('mode=1v1&private=1')))
  find('join').addEventListener('submit', (event) => {
    event.preventDefault()
    const value = code.value.trim()
    if (value) start(() => actions.online(`code=${encodeURIComponent(value)}`))()
    else notice.textContent = 'Enter the room code first'
  })
  onClick('leave', () => {
    actions.leave()
    show()
  })

  function show(message = '') {
    room.textContent = ''
    notice.textContent = message
    menu.hidden = false
  }

  return { show, showRoom(value: string) { room.textContent = `Room ${value}` } }
}
