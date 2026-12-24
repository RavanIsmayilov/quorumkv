const REPOSITORY = 'https://github.com/RavanIsmayilov/quorumkv'

export const isDemo = import.meta.env.MODE === 'demo'

export const DemoNotice = () => (
  <p className="bg-ink px-5 py-2.5 text-center text-sm text-mist sm:px-10">
    Simulated in your browser.{' '}
    <a href={REPOSITORY} className="text-paper underline underline-offset-4 hover:text-signal-soft">
      Run five real servers
    </a>
  </p>
)
