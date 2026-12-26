// These pages only show how the agent is built. The server reads it from the
// real agent, so the pages cannot be wrong, and they cannot change anything.
export function Llm({ agent }) {
  return (
    <>
      <div className="card">
        <dl>
          <dt>Model</dt><dd>{agent.model || 'unknown'}</dd>
          <dt>Reviewer</dt><dd>{agent.reviewer ? `${agent.reviewer}. It checks every suspicious finding.` : 'Off'}</dd>
          <dt>Server</dt><dd>{agent.server || 'unknown'}</dd>
          <dt>API key</dt><dd>Set in .env. It never leaves the server.</dd>
          <dt>Longest run</dt><dd>{agent.maxTurns} turns</dd>
          <dt>Sandbox</dt><dd>{agent.sandbox ? 'On. The whole agent runs in a container.' : 'Off. Start the app with SANDBOX=1 to turn it on.'}</dd>
        </dl>
      </div>
      <div className="card"><h2>System prompt</h2><pre>{agent.prompt}</pre></div>
      <div className="card"><h2>Added when you continue a session</h2><pre>{agent.chatPrompt.trim()}</pre></div>
    </>
  )
}

export function Skills({ agent }) {
  return agent.skills.map(s => (
    <details className="card" key={s.name}>
      <summary><b>{s.name}</b><span className="dim">{s.description}</span></summary>
      <pre>{s.text}</pre>
    </details>
  ))
}

const MAY = { allow: 'Allowed', ask: 'Asks a person', deny: 'Blocked' }

export function Tools({ agent }) {
  return (
    <ul className="rows">
      {agent.tools.map(t => (
        <li key={t.name}>
          <div>
            <span className="grow"><b><code>{t.name}</code></b><span className="dim">{t.description.split('\n')[0].replace(/ Available:$/, '')}</span>
              {t.permission === 'ask' && !agent.canApprove && <small>Nobody can answer on this page yet, so it is refused here. In the terminal, you can say yes.</small>}</span>
            {t.planOnly && <span className="pill">Only in plan mode</span>}
            {t.planning && !t.planOnly && <span className="pill">Also before you approve a plan</span>}
            {t.eventOnly && <span className="pill">Only after an event</span>}
            {t.checkOnly && <span className="pill">Only in a check or a question</span>}
            {t.chatOnly && <span className="pill">Only in a chat</span>}
            <span className={'status ' + t.permission}>{MAY[t.permission]}</span>
          </div>
        </li>
      ))}
    </ul>
  )
}
