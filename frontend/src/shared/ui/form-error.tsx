export const FormError = ({ error }: { error: Error | null }) =>
  error && (
    <p role="alert" className="mb-4 border-l-2 border-alarm bg-alarm/6 px-3 py-2.5 text-alarm">
      {error.message}
    </p>
  )
