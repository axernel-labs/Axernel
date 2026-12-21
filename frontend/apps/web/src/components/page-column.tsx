import { Outlet } from 'react-router-dom'

/** The centred column every list, detail and settings page sits in. A screen
 *  with its own side panel fills the sheet instead and stays outside it. */
export function PageColumn() {
  return (
    <div className="mx-auto w-full max-w-[1080px] px-8 pb-18 pt-10">
      <Outlet />
    </div>
  )
}
