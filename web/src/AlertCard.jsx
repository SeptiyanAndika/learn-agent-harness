export default function AlertCard({ alert }) {
  return (
    <section>
      <h2>{alert.title}</h2>
      <ul>
        {alert.flags.map(f => <li key={f.subject}><b>{f.subject}</b> {f.detail}</li>)}
      </ul>
    </section>
  )
}
