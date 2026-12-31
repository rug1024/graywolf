<script>
  import { onMount } from 'svelte';
  import ReleaseNoteCard from '../components/ReleaseNoteCard.svelte';
  import UpdateAvailableBanner from '../components/UpdateAvailableBanner.svelte';
  import { releaseNotes } from '../lib/releaseNotesStore.svelte.js';
  import { updates } from '../lib/updatesStore.svelte.js';

  let version = $state('');
  let commit = $state('');
  let platform = $state('');

  onMount(async () => {
    try {
      const d = await fetch('/api/version').then(r => r.json());
      version = d.version || '';
      commit = d.commit || '';
      platform = d.platform || '';
    } catch {}
    // Pull the full changelog for the What's new list below.
    // Re-runs every visit — cheap and keeps the list fresh if another
    // release lands while the tab is open.
    releaseNotes.fetchAll();
    // Refresh update status. The sidebar also primes this on mount,
    // but fetching here keeps About honest if the operator lands
    // directly on /about in a new tab.
    updates.fetchStatus();
  });
</script>

<div class="about-content">
  <section class="about-section" aria-labelledby="install-heading">
    <h2 id="install-heading" class="about-section-heading">This install</h2>
    <p class="about-version">Graywolf v.{version}</p>
    {#if commit && commit !== 'unknown'}
      <p class="about-build">
        {platform === 'android' ? 'Android dev build' : 'Build'}:
        <code>{commit.slice(0, 10)}</code>
      </p>
    {/if}
    <p class="about-copyright">&copy; 2026 Chris Snell, NW5W</p>
  </section>

  <section class="about-section mod-overview" aria-labelledby="mod-heading">
    <h2 id="mod-heading" class="about-section-heading">graywolf <span class="mod-name">MOD</span></h2>
    <p>Diese Server-Version ergänzt Graywolf um Anpassungen für den lokalen APRS-Betrieb.
      Grundlage ist <a href="https://github.com/chrissnell/graywolf" target="_blank" rel="noopener">Graywolf von Chris Snell</a>.
      Änderungen und Quellcode: <a href="https://github.com/rug1024/graywolf/tree/rollback-map-networks-2026-12-29" target="_blank" rel="noopener">rug1024/graywolf</a>.</p>
    <details open>
      <summary>Änderungen in dieser Mod-Version</summary>
      <ul>
        <li><strong>iGate:</strong> RF→IS-Hauptschalter mit passender Statusanzeige, Erhalt der Digipeater-Markierung *, Behandlung von CR/LF nur für die Internet-Ausgabe sowie angepasste Erreichbarkeits- und qAR/qAO-Prüfungen.</li>
        <li><strong>Nachrichten:</strong> vollständige Empfangskanalnamen, passende Kanalwahl für Antworten und ACKs sowie explizite Auswahl des Sendekanals.</li>
        <li><strong>Individueller Funkpfad:</strong> je Unterhaltung direkt, WIDE-Pfad, konkreter Digipeater oder eigener Pfad; optional NOGATE bzw. RFONLY. Gespeicherte Einstellungen gelten auch für automatische ACKs. „RF only“ wählt den Transport; RFONLY ist ein Marker im Funkpfad. Marker fordern fremde iGates auf, nicht ins Internet weiterzuleiten, garantieren dies aber nicht.</li>
        <li><strong>Logs:</strong> Paketsuche vor dem Trefferlimit, vollständige Tags und Kanalnamen, lokale Zeit, kompakte Entfernungen und wechselnde Hintergründe je System-Logeintrag.</li>
        <li><strong>Karte und Dashboard:</strong> kleinere, klarere Rufzeichenlabels mit Empfangsfarben für die dargestellte Position: APRS-IS grau, VHF blau, LoRa rosa; andere Kanäle und eigene TX neutral. Inter-Kartenschrift nur in Signal Light/Dark. Maidenhead-Locator aus den eigenen Koordinaten.</li>
        <li><strong>Vorgaben:</strong> metrische Einheiten, kanonisches OSM-Tileziel, Radar und Updateprüfung anfangs aus; aktivierte Updateprüfungen im 24-Stunden-Takt. Gespeicherte Bedienereinstellungen bleiben erhalten.</li>
      </ul>
    </details>
    <details>
      <summary>Sperrfunktionen und ihre Wirkung</summary>
      <ul>
        <li><strong>General → Receive filters:</strong> DAPNET/POCSAG-Filter schaltbar, standardmäßig ein. Aus erlaubt lokale Beobachtung neuer Inhalte; automatische Weiterleitung, Digi-Wiederholung und Antworten bleiben dafür gesperrt.</li>
        <li><strong>APRS-Stationen ignorieren:</strong> separate, standardmäßig ausgeschaltete Eingangssperre für Funk/KISS und APRS-IS. Wirkt vor Weiterleitung, Nachrichten, ACKs, Cache und Paketlog; prüft auch den inneren Third-Party-Absender. Bereits gespeicherte Karten-/Logeinträge werden ausgeblendet und nicht gelöscht.</li>
        <li><strong>RF→IS-Ausschlüsse:</strong> verhindern nur den Internet-Uplink dieser Quellen; direkt gehörte Stationen bleiben für die unabhängige Rückstreckenprüfung erfasst.</li>
        <li><strong>Bestehende Nachrichtensperre:</strong> verwirft eingehende Nachrichten vor Inbox und Auto-ACK. Sie ist keine globale Stations- oder Kartensperre. Die vorhandene Digipeater-Sperre betrifft Digi-Weitergabe.</li>
        <li>Bei Rufzeichenlisten sperrt ein Basisrufzeichen alle SSIDs, ein Rufzeichen mit SSID nur diese Station. Ein Call lediglich im Digi-Pfad wird durch die neue Eingangsliste nicht gesperrt. DAPNET-Filter aus hebt eine aktive Stationssperre nicht auf.</li>
      </ul>
    </details>
    <details>
      <summary>Übernommene Community-Beiträge</summary>
      <p>Zusätzlich sind Beiträge aus den offenen Upstream-PRs
        <a href="https://github.com/chrissnell/graywolf/pull/612">#612</a> (deaktivierte Beacons),
        <a href="https://github.com/chrissnell/graywolf/pull/662">#662</a> (KISS-Auswahl/Reconnect),
        <a href="https://github.com/chrissnell/graywolf/pull/685">#685</a> (Signal-Themes),
        <a href="https://github.com/chrissnell/graywolf/pull/686">#686</a> (Paketlog-Darstellung),
        <a href="https://github.com/chrissnell/graywolf/pull/689">#689</a> (Modem-Wiedergabe/PTT) und
        <a href="https://github.com/chrissnell/graywolf/pull/713">#713</a> (Abstand wiederholter Auto-ACKs, an die Mod-Pfade angepasst) integriert.
        Die verlinkten Beiträge nennen die jeweiligen Urheber. Signal Light/Dark sind Community-Themes und keine eigene Theme-Entwicklung.</p>
    </details>
  </section>

  <blockquote class="about-quote">
    <p>
      "And behold, I tell you these things that ye may learn wisdom; that ye may learn
      that when ye are in the service of your fellow beings ye are only in the service of your God."
    </p>
    <cite>
      <a href="https://www.churchofjesuschrist.org/study/scriptures/bofm/mosiah/2?lang=eng&id=p17#p17"
         target="_blank" rel="noopener">
        Mosiah 2:17
      </a>
    </cite>
  </blockquote>

  <section class="about-section" aria-labelledby="updates-heading">
    <h2 id="updates-heading" class="about-section-heading">Updates</h2>
    {#if updates.status === 'pending'}
      <p class="updates-pending">Checking for updates…</p>
    {:else if updates.status === 'current'}
      <p class="updates-current">You're on the latest version.</p>
    {:else}
      <UpdateAvailableBanner />
    {/if}
  </section>

  <section class="about-section whats-new" aria-labelledby="whats-new-heading">
    <h2 id="whats-new-heading" class="about-section-heading" tabindex="-1">What's new</h2>

    {#if releaseNotes.loading && releaseNotes.all.length === 0}
      <div class="skeleton-stack" aria-busy="true" aria-label="Loading release notes">
        <div class="skeleton-card"></div>
        <div class="skeleton-card"></div>
      </div>
    {:else if releaseNotes.error}
      <div class="notes-error" role="alert">
        Couldn't load release notes. Try refreshing.
      </div>
    {:else if releaseNotes.all.length === 0}
      <p class="notes-empty">No release notes yet.</p>
    {:else}
      <div class="notes-list">
        {#each releaseNotes.all as note (note.version)}
          <ReleaseNoteCard {note} compact={true} />
        {/each}
      </div>
    {/if}
  </section>

  <p class="about-license">
    Released under the
    <a href="https://www.gnu.org/licenses/old-licenses/gpl-2.0.html" target="_blank" rel="noopener">
      GNU General Public License v2.0</a>.
    You are free to redistribute and modify this software under the terms of the GPL 2.0.
  </p>
</div>

<style>
  .mod-overview { padding: 16px; background: var(--bg-secondary); border: 1px solid var(--border-color); border-left: 4px solid var(--accent); border-radius: var(--radius, 6px); font-size: 13px; line-height: 1.55; }
  .mod-name { color: #e02020; font-style: italic; }
  .mod-overview p { margin: 8px 0; }
  .mod-overview a { color: var(--accent); }
  .mod-overview details { margin-top: 12px; }
  .mod-overview summary { cursor: pointer; font-weight: 600; }
  .mod-overview ul { padding-left: 20px; margin: 8px 0; }
  .mod-overview li { margin-bottom: 8px; }
  .about-content {
    max-width: 560px;
  }

  /* Shared section wrapper — "This install", "Updates", "What's new". */
  .about-section {
    margin: 0 0 32px;
  }

  /* Shared heading style across all three About sections (formerly
     .whats-new h2 only). Kept the existing visual spec: 18px semibold,
     primary text, 12px bottom margin. */
  .about-section-heading {
    margin: 0 0 12px;
    font-size: 18px;
    font-weight: 600;
    color: var(--text-primary);
  }
  /* Remove the :focus outline ring on the programmatically-focused
     "What's new" heading — it gets a tabindex="-1" purely so the
     banner's dismiss handler can move focus here, not so keyboard
     users Tab into it. Hide the ring to avoid a surprising visual. */
  .about-section-heading:focus {
    outline: none;
  }

  .updates-pending,
  .updates-current {
    font-size: 13px;
    color: var(--text-muted);
    margin: 0;
  }

  .notes-list {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .skeleton-stack {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }
  .skeleton-card {
    height: 64px;
    border-radius: var(--radius);
    background: var(--bg-secondary);
    border: 1px solid var(--border-color);
    position: relative;
    overflow: hidden;
  }
  .skeleton-card::after {
    content: '';
    position: absolute;
    inset: 0;
    background: linear-gradient(
      90deg,
      transparent 0%,
      color-mix(in srgb, var(--text-muted) 12%, transparent) 50%,
      transparent 100%
    );
    animation: skeleton-shimmer 1.4s infinite linear;
  }
  @keyframes skeleton-shimmer {
    from { transform: translateX(-100%); }
    to { transform: translateX(100%); }
  }

  .notes-error {
    font-size: 13px;
    padding: 10px 12px;
    border-radius: var(--radius);
    color: var(--text-secondary);
    background: var(--bg-secondary);
    border: 1px solid var(--border-color);
  }

  .notes-empty {
    margin: 0;
    font-size: 13px;
    color: var(--text-muted);
  }

  .about-version {
    font-size: 14px;
    font-weight: 700;
    margin: 0 0 8px;
  }

  .about-build {
    font-size: 13px;
    color: var(--text-secondary);
    margin: -2px 0 8px;
  }

  .about-build code {
    font-size: 12px;
    padding: 1px 5px;
    background: var(--bg-secondary);
    border-radius: 3px;
  }

  .about-copyright {
    font-size: 14px;
    color: var(--text-secondary);
    margin: 0;
  }

  .about-license {
    font-size: 14px;
    line-height: 1.6;
    color: var(--text-secondary);
    margin: 0;
  }

  .about-license a {
    color: var(--accent);
  }

  .about-quote {
    margin: 0 0 32px;
    padding: 16px 20px;
    border-left: 3px solid var(--accent);
    background: var(--bg-secondary);
    border-radius: 0 var(--radius) var(--radius) 0;
  }

  .about-quote p {
    font-style: italic;
    line-height: 1.7;
    margin: 0 0 12px;
    color: var(--text-primary);
  }

  .about-quote cite {
    font-style: normal;
    font-size: 13px;
    color: var(--text-secondary);
    display: block;
    text-align: right;
  }

  .about-quote cite a {
    color: var(--accent);
  }

  @media (prefers-reduced-motion: reduce) {
    .skeleton-card::after {
      animation: none;
    }
  }
</style>
