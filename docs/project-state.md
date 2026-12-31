# Graywolf: verbindliche Projektakte

Stand: 31. Dezember 2026. Vor jeder Arbeit vollstaendig lesen.
Diese Datei beschreibt den aktuellen Beschlussstand. Fruehere AGENTS-,
Fork- und Android-Notizen gelten nur, soweit sie hier nicht abgeloest sind.
Eine aktuelle ausdrueckliche Nutzeraenderung wird zuerst hier eingetragen.

## Geltungsbereich

- Aktiv: Raspberry-Pi-/Linux-ARM64-Server, graywolf und graywolf-modem.
- Android ist eingestellt: weder Pflege, Aenderungen, Builds, APK-Signierung
  noch Auslieferung neuer APKs. Ein allgemeines "build" meint nur Raspi/Server.
  Keine Wiederaufnahme aus alten Branches oder alten Freigaben ableiten.
  Nur eine ausdrueckliche neue Nutzerentscheidung kann dies aendern.
- MeshCom wird nicht mehr in Graywolf eingebunden.
- Karten-Kanalzuordnung, Empfangsnetzfilter, MC-Badges und LoRa-iGate-Selektor
  sind zurueckgenommen. Normale Funkkanaele und LoRa-KISS bleiben erhalten.
- Die gelieferten Signal-Themes samt Fonts bleiben. Private Themes und
  globale Inter-Eingriffe werden nicht wieder aufgenommen.
- Tracker-Firmware gehoert in einen anderen Chat; keine Tracker-Builds hier.
- Alte Android-Quellen, APKs und gesicherte Signaturschluessel nur archivieren;
  weder loeschen noch als laufenden Arbeitsauftrag behandeln.

## Beschlossen, gebaut, installiert

| Bereich | Gesicherter Stand | Noch nicht belegt |
| --- | --- | --- |
| Server | Build 290d26a9, Workflow 53034411815 erfolgreich; zehn Go-Pakete, 621 Webtests, native ARM64 Go/Rust-Builds und Versionsgleichheit bestanden. ZIP, INSTALL-Raspi-290d26a9.txt und Pruefsummen unter /graywolf/Server-290d26a9 gesichert. Vorherige Builds: da7932b6, b4488edf, c8388ee7. | Installation und Funkpruefung auf dem Nutzer-Raspi noch offen. Browserpruefung mit Mock-API bestanden; letzte explizit genannte installierte Kennung: 643c60ea. |
| Android | Eingestellt. Der am 29. Dezember irrtuemlich gebaute Stand 4add44ba ist historischer Bestand, kein Auftrag zur weiteren Pflege. | Keine weitere APK erstellen oder empfehlen. |
| LoRa-Empfang | Empfang am 27. Dezember durch Logs und TCP-Zaehler belegt; LoRa-KISS bleibt. | Ursache der vorherigen Empfangspause ist ungeklaert; kein bewiesener MeshCom- oder Kanalzuordnungsfehler. |

Aktiver Serverzweig: rollback-map-networks-2026-12-29.
Der Quellstand vor der zurueckgenommenen Kartenfunktion war 6b8fcfca.
Die Paketsuchkorrektur aus 981c74fe bleibt. Bei Historydaten Zusatzzeilen
und Spalten erhalten; reservierte rx:-Kopien nicht als Stationen laden.
Keine Laufzeitdatenbank oder gespeicherte Einstellungen ungefragt aendern.

## Erhaltene Funktionen und Einstellungen

| Bereich | Gültige Vorgabe | Quellbeleg / Grenze |
| --- | --- | --- |
| RF→IS | Ein Hauptschalter steuert sämtliche Uplink-Pfade; Dashboard zeigt seinen tatsächlichen Zustand. Android darf nicht unbeabsichtigt als zusätzliches iGate aktiviert werden. | `pkg/igate`, `pkg/app`, `lib/igateDashboard.js`; Anzeige und Weiterleitung nicht aus bloßer Internetverbindung ableiten. |
| APRS-IS-Ausgabe | Digipeater-Sterne erhalten; CR/LF vor der Internet-Ausgabe behandeln; ursprüngliches RF-Paket bewahren. | `pkg/igate/tnc2_test.go`; empfangene Rohdaten nicht nachträglich umschreiben. |
| Ausschlusslisten | Konfigurierbare RF→IS-Quellenliste ohne fest eingebaute persönliche Rufzeichen; separate DAPNET/POCSAG-Regeln erhalten. | `pkg/igate/source_exclusion_test.go`, `rf_to_is_blocklist_test.go`. |
| Downlink / qAR/qAO | Direkt gehörte Quellen unabhängig vom Uplink erfassen; qAR nur bei passender direkter RF-Erreichbarkeit und möglicher Rückstrecke. | `pkg/igate/qconstruct_test.go`, `is_to_rf_spec_test.go`; deaktivierte Filterzeilen nicht wieder einschalten. |
| Nachrichtenkanal | Empfangskanal mit vollständigem Namen sichtbar machen; Antworten und ACKs über den passenden RF-Kanal. Explizite TX-Kanalwahl erhalten. | `components/messages/reply-channel.js`, `pkg/messages`; kein pauschaler erster Kanal. |
| Nachrichtenpfad | Send path als Transport und APRS packet path als Funkpfad unterscheiden. Dropdown einschließlich RFONLY, NOGATE und konkretem Digi-Rufzeichen; Erklärung für Einsteiger; Einstellungen je Unterhaltung. | `RFPathPicker.svelte`, `ComposeNewModal.svelte`, `rf-path.test.js`; Marker sind Aufforderungen an fremde iGates, keine Garantie. |
| Wiederholte ACKs | Übernommene #713-Anpassung mit #641-Pfaden und 30 Sekunden Abstand je RF-Kanal/Peer/Nachrichten-ID erhalten. | `pkg/messages/preflight_test.go`; APRS-IS getrennt, Reservierung bei fehlgeschlagenem Submit freigeben. |
| Beacons / #612 | Explizit deaktivierte Beacons bleiben bei Anlage deaktiviert; ausgelassener Wert verwendet weiterhin den vorgesehenen Standard. IS-only bleibt unabhängig vom RF-Kanal. | `pkg/configstore/store.go`, `pkg/webapi/dto/beacon.go`; #612 ist diese Beacon-Korrektur, kein GPS-Patch. |
| KISS / #662 | Bestehende serverseitige Picker-/Reconnect-Korrekturen, Netzwerk-KISS und TX-Freigaben erhalten; keine Android-/BLE-Weiterentwicklung. | Übernommen in `b6cfca4`; eine verbundene KISS-Schnittstelle allein beweist weder TX-Freigabe noch Funkzustellung. |
| Messages / Logs | Filter-/Löschen-Schaltflächen dürfen sich nicht überdecken. Tags vollständig und bei Bedarf umbrechend; vollständige Kanalnamen, Ch:/Dist:, ganze Entfernungen und lokale Zeit. | Aktueller PacketLogViewer aus #686 mit Tag-Korrektur; alte feste Spaltenbreiten und kombinierte DETAILS-Anordnung nicht zurückholen. |
| Paketsuche | Suchtext und Richtung vor dem Trefferlimit auf dem Server filtern; verzögerte Antworten dürfen neuere Auswahl nicht überschreiben. | `packetlog.Query`, `Logs.svelte`; im ausgelieferten Serverbuild c8388ee7 enthalten; Installation noch nicht bestaetigt. |
| Empfangsnetze / MeshCom | Zurückgenommen: keine Karten-Kanalzuordnung, Empfangsnetzfilter, MC-Badges oder LoRa-iGate-Klassifizierung. | Stationscache/History/API wieder auf Basis 6b8fcfca; alte reservierte Historyzeilen werden ohne Datenlöschung ausgeblendet. |
| Kartenfilter | Direct RX und RF Only sind zusätzliche einschränkende Filter. Bestehende Benutzerauswahl erhalten; bei frischer Konfiguration beide aus. | `layer-toggles-core.js`; der Nutzer bestätigte mehr Stationen nach Ausschalten von Direct RX. Kein daraus abgeleiteter Empfangsdefekt. |
| Themes / Schriften | Gelieferte Signal Light/Dark aus #685 erhalten, mit der am 30. Dezember beschlossenen lokalen Kartenlabel-Anpassung (12 px Inter, Empfangsfarben); andere gelieferte Paletten bleiben wählbar. | Private Signal/Signal Night/Neon-Themes und globale Inter-Overrides sind abgelöst; nur gespeicherte Theme-ID-Aliase bleiben. |
| Karte / OSM | Kanonisches OSM-Tileziel, metrische Darstellung, einheitenbewusster Maßstab, ursprünglicher Kompass, Karten-Service-Isolierung. | OSM-URL allein garantiert keine Behebung eines browserabhängigen Zugriffsblocks. Kompass unveraendert lassen; begrenzte Kartenlabel-Ausnahme vom 30. Dezember siehe unten. |
| Weitere Defaults | Radar aus ohne unnötiges Polling; Updateprüfungen standardmäßig aus, bei Aktivierung 24-Stunden-Takt; euro.aprs2.net, Großschreibung von Rufzeichen, Buildkennung und neueste Logeinträge zuerst erhalten. | Bereits gespeicherte Bedienereinstellungen nicht mit Standardwerten überschreiben. Startup/Reload können bei aktivierten Updateprüfungen weiterhin einen Abruf auslösen. |
| Modem / #689 | Begrenztes Warten auf abgeschlossene Wiedergabe und bestehende PTT-Fehlerbehandlung erhalten. | Quellcodeübernahme ersetzt keinen AIOC-/Funk-Hardwaretest. |

## Kartenlabels: beschlossene Farben und geplanter Build (30. Dezember 2026)

- Bestaetigt: APRS-IS dunkelgrau `#374151` mit weisser Schrift,
  VHF APRS blau `#0057B8` mit weisser Schrift, LoRa APRS rosa `#F9A8D4`
  mit schwarzer Schrift. Orange und Gelb sind ausdruecklich verworfen.
- Der Nutzer hat den Serverbuild jetzt ausdruecklich beauftragt; Android
  bleibt eingestellt. Die besprochene Kartenlabel-Verbesserung umfasst
  12 px Inter mit Gewicht 600, deckende Hintergruende und schaerfere
  Positionierung. Dies ersetzt nur fuer Kartenlabels die fruehere Vorgabe,
  die gelieferte Kartenschrift unveraendert zu lassen. Kein globaler Inter-Eingriff.
- Die Farbe bezeichnet den Empfangsweg der dargestellten Position:
  APRS-IS oder vorhandener Funkkanal (VHF 1, LoRa 4). Nicht aus Rufzeichen,
  SSID, TOCALL oder einer LoRa-Erwaehnung auf den Empfangsweg schliessen.
  Unbekannte Kanaele neutral lassen; eigene TX-Pakete nicht als RX ausgeben.
- Bestehende Bevorzugung der RF-Kopie fuer dieselbe Position beibehalten;
  gleichrangige RF-Kopien behalten die vorhandene Juengster-gewinnt-Regel.
  Keine neuen Empfangsnetzfilter, Kanalzuordnungsmenues, History-Kopien oder
  MeshCom-Funktionen. Empfang, Routing, Nachrichten und gespeicherte Daten
  bleiben von dieser Darstellungsaenderung unberuehrt.
- Status: implementiert, getestet, als b4488edf gebaut und ausgeliefert.
  Workflow 52825510748 / Job 163521764953 erfolgreich: acht Go-Pakete,
  620 Webtests, Web-Produktionsbuild, native ARM64-Builds und identische
  Programmversionen v0.14.14-mod-b4488edf. Artefakt 18270624649.
  ZIP SHA-256: 0b5822a8215c16d2257edc3f12bd65976b759c42ae00bcd1c85ff7ac093a886a.
  Visuelle Browserpruefung lokal nicht moeglich (kein Browserbinary,
  Download blockiert); Nutzerinstallation und Sichtpruefung noch offen.
  Upstream erneut geprueft: Main bde16a17; keine neuen Aenderungen uebernommen.
  Beide Android-Workflows bleiben disabled_manually, kein Android-Build.
  Vor dem Build die aktuelle Upstream-Pruefung und die Scope-Sperre ausfuehren.

## Fuer den darauffolgenden Build vorgemerkt (30. Dezember 2026)

- System Logs: abwechselnde, dezente Zeilenhintergruende zur besseren
  Lesbarkeit. Pro vollstaendigem Logeintrag faerben, auch wenn dieser
  mehrere sichtbare Zeilen umfasst. Bestehende Log-Level-Farben erhalten;
  Signal Light/Dark beruecksichtigen. Nicht Teil des laufenden Kartenlabel-Builds.

## Gesammelte Rueckmeldung vom 31. Dezember 2026 (kein Buildauftrag)

- Der Nutzer bestaetigt: Die neue Kartenschrift sieht gut aus, ist aber
  zu gross. Fuer den naechsten ausdruecklich beauftragten Serverbuild die
  Rufzeichenlabels verkleinern; Inter, Schaerfe und bestaetigte Grau-/Blau-/
  Rosa-Farben erhalten. Kompakter Entwurf: 11 statt 12 px, 14 px Zeilenhoehe
  und weniger Innenabstand. Noch keine Codeaenderung fuer diese Rueckmeldung.
- Die Screenshots zeigen DL0GY in Messaging / Blocked call signs und
  DL0GY-13 weiterhin auf der Karte. Codeanalyse bestaetigt: Diese Liste
  verwirft eingehende Nachrichten inklusive Auto-ACK, mit SSID-uebergreifendem
  Match bei nacktem Rufzeichen. Sie filtert weder Stationscache/Karten-API
  noch Paketlog oder iGate-/Digipeater-Pfade. Das ist der bestehende Umfang,
  kein Fehler beim SSID-Abgleich und kein Beleg fuer eine ignorierte Sperre.
- Karten-Ausblendung blockierter Stationen ist eine gesonderte moegliche
  Funktion, bisher nur zur Diskussion; keine automatische Ausweitung der
  Nachrichtensperre auf Routing, iGate, Empfang oder Datenhaltung.
- Bestehende Vormerkung der System-Log-Wechselhintergruende bleibt erhalten.
  Heute nur sammeln und analysieren: keinen Server- oder Android-Build starten.

## Logoauswahl vom 31. Dezember 2026 (fuer spaeteren Serverbuild)

- Der Nutzer hat aus der gezeigten Grafik Variante 1 / BRUSH ausgewaehlt.
- Bestehenden grauen Wolf und den Schriftzug graywolf erhalten; darunter
  ein rotes, schraeg nach rechts ansteigendes MOD als Grafik, mit rauer
  Pinselstruktur und rotem Unterstrich. Nicht Variante 2 / TAG oder 3 / BLOCK.
- Fuer die Seitenleiste kompakt ausarbeiten, ohne unnoetig hohe Kopfzeile.
  Die Auswahl ist vorgemerkt; Asset-Integration und Build noch nicht erfolgt.
- Kleinere Kartenlabels und System-Log-Wechselhintergruende bleiben ebenfalls
  vorgemerkt. Weiterhin nur sammeln, kein neuer Buildauftrag. Android bleibt aus.

## About-Seite: gewuenschte Mod-Uebersicht (31. Dezember 2026)

- Nutzerauftrag: Auf About deutlich hervorheben, worin graywolf-mod vom
  Original abweicht. Zuerst einen Entwurf zeigen; noch nicht einbauen oder bauen.
- Vorgeschlagene Platzierung: eigener hervorgehobener Graywolf-Mod-Abschnitt
  direkt unter Versions-/Buildanzeige, mit Links zum Original und Fork.
- Ergaenzung auf Nutzerwunsch: Sperrfunktionen deutlich beschreiben,
  einschliesslich RF→IS-Rufzeichen-Ausschluessen und DAPNET/POCSAG-iGate-
  Filterung. Vorhandene Nachrichten-/Digipeater-Sperren mit ihrer begrenzten
  Wirkung erlaeutern und nicht pauschal als neue Mod-Erfindung ausgeben.
  Nacktes Rufzeichen gegenueber einzelner SSID erklaeren. Nachrichten-
  Sperren sind keine Karten-Ausblendung und kein globales Empfangsverbot.
- Individuelle Nachrichtenpfade ausdruecklich hervorheben: je Unterhaltung
  direkt, WIDE-Pfad, konkreter Digipeater oder eigener Pfad; optional
  NOGATE bzw. RFONLY. Gespeicherte Wahl und passende Auto-ACK-Pfade nennen.
  Transport RF only und Pfadmarker RFONLY unterscheiden; fremde iGates
  muessen Marker beachten, eine Garantie gegen Internetweitergabe besteht nicht.
- Inhalt anhand des tatsaechlich gebauten Standes pflegen: RF/IS-Schalter
  und Protokollkorrekturen, Ausschlussregeln, Nachrichtenkanal/-pfad,
  Logsuche/-darstellung, Kartenlabels/-farben und angepasste Defaults.
- Vorab integrierte Community-PRs (u.a. #612, #662, #685, #686, #689, #713)
  gesondert kenntlich machen und Originalautor/Beitragenden korrekt nennen.
  Signal-Themes sind keine eigene Theme-Entwicklung.
- Vorgemerkte Funktionen nicht als bereits enthalten ausgeben. Die bestehende
  Lizenz und Urheberangabe bleiben erhalten. Entwurf noch nicht bestaetigt.

## Kartenschrift nur in Signal-Themes (31. Dezember 2026)

- Neue ausdrueckliche Vorgabe: Die aktuell verwendete Inter-Kartenschrift
  soll ausschliesslich in Signal Light und Signal Dark verwendet werden.
  Andere Themes erhalten wieder ihre jeweilige Kartenschrift aus den
  vorhandenen Theme-Tokens (bisher var(--font-mono)).
- Dies begrenzt die am 30. Dezember global in LiveMapV2 gesetzte Inter-
  Kartenlabel-Regel. Rufzeichenlabels und zugehoerige Temperaturchips
  konsistent nach dem aktiven Theme behandeln; keine globale UI-Schrift aendern.
- Empfangsfarben Grau/Blau/Rosa bleiben davon unabhaengig erhalten.
  Die bereits gewuenschte Verkleinerung der Labels bleibt vorgemerkt.
- Nur als Vorgabe dokumentiert; CSS-Umsetzung und neuer Build noch ausstehend.
  Kein Buildauftrag durch diese Rueckfrage.

## Fruehe APRS-Rufzeichensperre: Machbarkeitsanalyse (31. Dezember 2026)

- Nutzer fragt nach moeglichst fruehem Verwerfen ausgewaehlter Stationen
  bei kleinem Aenderungsumfang und geringer Regressionsgefahr. Noch Analyse,
  keine Freigabe zur Implementierung und kein Buildauftrag.
- Befund: dispatchRxFrame (pkg/app/rxfanout.go) vereint Modem- und KISS-
  TNC-Empfang; dort wird bereits nach AX.25-Decode vor Broadcast/Digi/
  APRS-Verteilung/Cache/Log die DAPNET-Policy geprueft. APRS-IS hat einen
  separaten fruehen Eingang in Igate.handleISLine (pkg/igate/igate.go),
  vor IsRxHook und IS→RF-Entscheidung. Eine gemeinsame Sperrpruefung an
  beiden Eingaengen ist ueberschaubar; aprsfanout oder Messages allein
  waere fuer eine vollstaendige Eingangssperre zu spaet.
- Vorgeschlagener sicherer Umfang: separate, standardmaessig leere APRS-
  Eingangsliste; Basisrufzeichen sperrt alle SSIDs, qualifiziertes Call nur
  diese SSID. Bestehende Nachrichten-, Digi- und RF→IS-Listen unveraendert
  lassen; Connected-Mode-AX.25 nicht nebenbei beeinflussen.
- Absender pruefen; bei Third-Party auch urspruenglichen inneren Absender.
  Ein blosses Vorkommen des Calls als Digi im Pfad oder im Kommentar darf
  keine fremden Pakete unterdruecken. Bestehende Parser wiederverwenden.
- Minimaler Header-/Absender-Decode bleibt notwendig; Demodulation und die
  Funk-Kanallast werden damit nicht reduziert. Keine Behauptung, dass CPU-
  Last oder eine Empfangsstoerung dadurch geloest wird.
- Historische Karten-/Cacheeintraege gesondert beachten: das Verwerfen neuer
  Pakete entfernt vorhandene Stationen nicht automatisch. Eine Anzeige-
  Ausblendung unter aktueller Sperrliste ist dem Loeschen von Daten vorzuziehen.
- Bei spaeterer Umsetzung Regressionen fuer beide Eingaenge, leere Liste,
  SSID-Grenzen, Third-Party, erlaubte Pakete ueber gesperrte Pfad-Digis,
  ausbleibende Weiterleitung/ACKs/Cache-/Logeintraege und Altbestand pruefen.

## Zwei Empfangsfilter unter General (31. Dezember 2026)

- Nutzerentscheidung: Beide Schalter unter General / Preferences unterbringen.
  Der Nutzer moechte DAPNET/POCSAG zeitweise sichtbar machen, um die dort
  veroeffentlichten Inhalte zu pruefen und den jeweiligen Betreiber anzusprechen.
  Die bisherige Sammelphase und die Build-Sperre bleiben bestehen.
- Vorgesehene Gruppe: Empfangsfilter, zwei unabhaengige, gespeicherte Schalter.
  1. DAPNET/POCSAG ausfiltern: standardmaessig EIN (bisheriger Zustand).
     AUS laesst neu eintreffende Inhalte in die lokale Anzeige / Logs / Karte.
     Bestehende DAPNET-Weiterleitungssperren getrennt davon erhalten; das
     Beobachten soll keine zusaetzliche Funk- oder APRS-IS-Weitergabe ausloesen.
     Beim RF-Eingang deshalb insbesondere den Digi-Pfad mit absichern.
  2. APRS-Stationen ignorieren: standardmaessig AUS, separate leere
     Rufzeichenliste direkt darunter; Basisrufzeichen fuer alle SSIDs,
     vollstaendiges Rufzeichen fuer eine einzelne SSID.
- Globale Eingangssperre wirkt fuer Funk/KISS und APRS-IS vor Verteilung.
  Ist ein Absender global ignoriert, macht DAPNET-Filter AUS ihn nicht sichtbar;
  zum Beobachten muss dann auch die Station freigegeben werden.
- Ausschalten eines Filters rekonstruiert keine zuvor verworfenen Pakete.
  Rohinhalt, Quelle, Pfad, Empfangskanal und Empfangszeit zugelassener Pakete
  sollen fuer die spaetere Auswertung erhalten bleiben.
- About-Entwurf um diese Schalter und ihren jeweiligen Umfang ergaenzen,
  sobald sie tatsaechlich implementiert sind; nicht als bereits ausgeliefert
  darstellen. Weiterhin keine automatische Kopplung an Nachrichten-Blockliste.
- Status: verbindlich vorgemerkt; keine Programmdatei geaendert,
  keine Tests / Release-Builds oder Android-Arbeiten fuer diese Vormerkung.

## Dashboard: Maidenhead-Locator bei Position (31. Dezember 2026)

- Nutzerwunsch: Im Dashboard-Positionsfeld zusaetzlich den aus den
  angezeigten Koordinaten berechneten Maidenhead-Locator zeigen.
- Sechsstellig direkt unter/neben den Koordinaten, kompakt; Beispiel
  51.5174 N / 7.2264 E ergibt JO31om. Bestehende Zeile fuer GPS / Fixed
  Position und Hoehe erhalten, keine unnoetig grosse Positionskarte.
- Vorhandene Funktion toMaidenhead aus web/src/lib/map/maidenhead.js
  wiederverwenden. Bei GPS mit der aktuellen angezeigten Position
  aktualisieren; bei fehlender/ungueltiger Position keinen Locator erfinden.
- Rein lokale Berechnung, keine externe API und keine Aenderung an den
  gespeicherten Stationskoordinaten. Bisher nur vorgemerkt, kein Buildauftrag.

## Actions: doppelte Anlagebuttons entfernen (31. Dezember 2026)

- Nutzerfreigabe: Die redundant angezeigten Buttons in leeren Listen entfernen.
  New Action bleibt im Seitenkopf; New Credential bleibt am Abschnittskopf.
  In den leeren Listen nur die bisherigen Erklaertexte anzeigen.
- Die erhaltenen Buttons oeffnen weiterhin die vorhandenen Dialoge.
  Keine Aenderung an Credentials, OTP-Pruefung oder Actions-Verarbeitung.
- Dieser einzelne Oberflaechenpunkt darf jetzt im Quellcode angepasst werden.
  Die anderen gesammelten Punkte bleiben vorgemerkt; kein Release-Build.
- Status: im Quellcode umgesetzt; Svelte-Syntax und genau ein Anlagebutton
  je Bereich geprueft. Kein Laufzeittest, kein Build und keine Auslieferung.

## Serverbuild freigegeben (31. Dezember 2026)

- Ausdruecklicher Nutzerauftrag: Build mit allen gesammelten Punkten starten.
  Die bisherigen Sammel-/Build-Sperren fuer diese Punkte sind damit abgeloest.
- Ausgangspunkt: 77c158fb, aktiver Serverzweig unveraendert. Umsetzen und
  pruefen: kleinere Kartenlabels, Inter nur Signal Light/Dark, System-Log-
  Wechselhintergruende, Brush-Logo Variante 1, About-Mod-Uebersicht samt
  Sperrfunktionen/Nachrichtenpfaden, beide Empfangsfilter unter General,
  Dashboard-Locator und bereits korrigierte doppelte Actions-Buttons.
- WLAN-Anbindung IC-705 ausdruecklich verworfen. Beacon-Pfad aendert der
  Nutzer selbst auf leer; keine Konfigurations-/Beacon-Standardaenderung.
- Android und MeshCom bleiben eingestellt. Bestehende Funk-/KISS-/Routing-
  Funktionen und Einstellungen bleiben erhalten. Nur Linux ARM64 ausliefern,
  mit Installationsanleitung als TXT und Pruefsummen.
- Upstream vor Beginn geprueft: Main bde16a17, letzte Aktivitaeten #721/#720,
  #719/#718 unveraendert. Keine weiteren unselektierten PRs integrieren.
- Status: gesammelt beschlossene Aenderungen implementiert. Lokal bestanden:
  Go-Regressionen in zehn Paketen (einschliesslich configstore/packetlog),
  621 Webtests, Web-Produktionsbuild und gezielte Race-Pruefung in fuenf
  Paketen. Browserpruefung mit Mock-API: Anlagebuttons/Modal, Filterspeichern,
  Locator, Logo, Log-Wechselhintergruende, About, Entfernen alter Marker/
  Trails bei Filterwechsel und 11-px-Schrift nur in Signal Light/Dark.
  Kein Funk-/Hardwaretest und noch kein ausgelieferter neuer Build.
- Umsetzung der Empfangsfilter: additive eigene Konfiguration; Vorgaben
  DAPNET ein und globale Stationssperre aus mit leerer Liste. Atomare
  Laufzeit-Snapshots vermeiden Datenbankabfragen je Paket und Neustarts der
  Schnittstellen. DAPNET-Beobachtung bleibt lokal, auch kein KISS-/AGW-
  Broadcast und keine automatische Antwort. Vorhandene History bleibt.
- Beim Installieren sind deshalb keine bestehenden Rufzeichenlisten
  automatisch in die neue globale Eingangsliste uebernommen. Die bisherige
  Nachrichtensperre bleibt bewusst auf Nachrichten begrenzt.

## Serverbuild da7932b6 abgeschlossen und ausgeliefert (31. Dezember 2026)

- Quellrevision da7932b6b0b93f80e866254696e8f87fbde2d360; nativer ARM64-
  Workflow 52975502012 / Job 164021637511 erfolgreich. Beide Programme:
  v0.14.14-mod-da7932b6. Artefakt 18334357742, ZIP 11118667 Bytes.
- ZIP SHA-256: b68052a6af80c8af78e33b5f5e22659a94a0615bde7a0985f0c7eca7b9f82f88.
  ZIP-Digest mit GitHub abgeglichen, beide ELF-Architekturen aarch64 und
  enthaltene Binaer-Pruefsummen geprueft. INSTALL.txt stimmt mit der Vorlage
  ueberein und besteht bash -n; Programme/Daten getrennt sichern.
- Alle im freigegebenen Umfang gesammelten Punkte sind umgesetzt und in
  diesem Build enthalten: kleinere Labels, Signal-exklusive Inter-Kartenschrift,
  Log-Wechselhintergruende, Brush-Logo 1, About-Mod-Uebersicht, General-
  Empfangsfilter, Dashboard-Locator und bereinigte Actions-Buttons.
  Die vorherigen Vormerkungen / Sammel-Sperren sind fuer diese Punkte erledigt.
- Auf ARM64: zehn Go-Testpakete und 621 Webtests bestanden, Web-Produktions-
  build und beide nativen Programme erfolgreich. Zusaetzlich lokale Race-
  Pruefung und Browserchecks mit Mock-API bestanden (siehe Freigabeabschnitt).
- Ausgelieferte Dateien in /graywolf/Server-da7932b6 gesichert:
  graywolf-mod-linux-arm64-go-rust.zip, INSTALL-Raspi-da7932b6.txt,
  sha256-binaries.txt, SHA256SUMS.txt und build-verification.json.
- Neue globale Stationssperre bleibt ab Werk AUS mit separater leerer Liste;
  bestehende Nachrichtensperren werden nicht ungefragt uebernommen. DAPNET-
  Filter ab Werk EIN, beide Einstellungen unter General / Receive filters.
- Keine Android-Arbeit, beide Workflows weiterhin disabled_manually.
  MeshCom bleibt zurueckgenommen. WLAN IC-705 nicht weiterverfolgen;
  Beacon-Pfad stellt der Nutzer selbst leer. Kein Funk-/Hardwaretest und
  noch keine bestaetigte Installation dieses neuen Builds.

## About-Texte bereinigen (31. Dezember 2026, nach Build da7932b6)

- Nutzerauftrag fuer den naechsten Build: In der Mod-Uebersicht keinerlei
  Hinweis auf standardmaessige oder aktivierte Updatepruefungen / 24-Stunden-
  Takt erwaehnen. Der General-Schalter und seine Funktion bleiben erhalten.
- Wirksamer Standard geprueft: GetUpdatesConfig liefert ohne gespeicherte
  Zeile Enabled=false; der Webstore startet ebenfalls false. Der Checker
  kehrt bei deaktivierter Konfiguration vor dem externen Abruf zurueck.
  Vorhandene explizit gespeicherte Einstellungen nicht ueberschreiben.
- Quellbefund: Der alte GORM-Spaltendefault im Modell lautet noch true.
  Die verwendeten Lese-/Schreibhelfer umgehen ihn explizit (fehlende Zeile
  false, Inserts/Updates mit vollstaendigen bool-Werten); keine Schema- oder
  Laufzeitdatenbankaenderung fuer diese reine Textkorrektur.
- Zusaetzlich das religioese Zitat samt Mosiah-Quellenlink auf About
  entfernen; zugehoerige unbenutzte CSS-Regeln bereinigen. In web/src und
  web/themes keine weiteren entsprechenden Zitate gefunden.
- Status: im Quelltext umgesetzt, Svelte-Syntax und Diff geprueft; fuer den
  naechsten Serverbuild vorbereitet. Ausgeliefert bleibt da7932b6. Kein Build.

## Rotes MOD auf dem Login-Screen (31. Dezember 2026)

- Nutzerwunsch: Das rote MOD fehlt auf der Anmeldung; fuer den naechsten
  Serverbuild auch dort direkt unter dem graywolf-Schriftzug anzeigen.
- Dieselbe freigegebene Brush-Grafik web/src/assets/mod-brush.png wie in
  der Seitenleiste wiederverwenden, kompakt mit 76 x 34 px Darstellungsflaeche.
  Gilt fuer Anmeldung und den gemeinsamen Kopf der Ersteinrichtung.
- Keine Aenderung an Authentifizierung, Zugangsdaten oder Formularverhalten.
- Status: im Quelltext umgesetzt; Svelte-Syntax und Diff geprueft.
  Kein Build; ausgeliefert bleibt da7932b6. About-Bereinigung bleibt vorgemerkt.

## Logo in Kleinbuchstaben (31. Dezember 2026)

- Neue Nutzerentscheidung: Das grafische MOD wird zu mod in echten
  Kleinbuchstaben, sowohl auf Haupt-/Seitenleisten- als auch Login-Screen.
  Dies ersetzt die Grossbuchstaben-Vorgabe fuer die gemeinsame Grafik.
- Roten schraegen Brush-Stil und Unterstrich erhalten. Dieselbe Datei
  web/src/assets/mod-brush.png an allen vorhandenen Logostellen verwenden;
  keine unterschiedlichen Grafiken fuer Hauptansicht und Anmeldung.
- Vorhandene kompakte Darstellungsabmessungen beibehalten, Alternativtext
  an den Grafikstellen auf mod anpassen. Authentifizierung unveraendert.
- Status: Grafik in echten Kleinbuchstaben erstellt und visuell geprueft;
  gemeinsam eingebunden, Alternativtexte und Svelte-Syntax geprueft.
  Weiterhin kein Build; ausgeliefert bleibt da7932b6.

## Kompakte APRS-Logansicht bestaetigt (31. Dezember 2026)

- Nutzer hat die zuletzt gezeigte Variante mit duennen schwarzen
  Trennlinien ausdruecklich akzeptiert und zum Speichern beauftragt.
- Pro Paket zwei kompakte Zeilen: oben Zeit, vollstaendige Typ-/Beacon-Tags,
  RX RF / TX RF, Quelle/Ziel, Pegel, Kanal und Entfernung; direkt darunter
  die Rohpaketzeile ueber die vorhandene Breite. Keine eigene dritte Zeile
  nur fuer RX RF / TX RF; bisherige lesbare Schriftgroesse beibehalten.
- Keine weissen Zwischenraeume oder Trennstreifen zwischen Paketeintraegen.
  Stattdessen eine duenne schwarze horizontale Linie (1 CSS-px) zwischen
  vollstaendigen Eintraegen, nicht zwischen den beiden Zeilen eines Pakets.
  Keine zusaetzlichen vertikalen Trennlinien und keine groesseren Abstaende.
- Bestehende RX-/TX-Hintergrundfarben, linke Farbstreifen, vollstaendige Tags,
  Kanalnamen, Rohinhalte, Filter und Bedienfunktionen erhalten.
- Verbindliche visuelle Referenz: die im Chat unmittelbar vor der Freigabe
  gezeigte Vorschau mit schwarzen Linien; lokaler Bildname
  exec-5fba8f0d-c990-4c66-8445-775f0f760cd3.png.
- Status: Entwurf bestaetigt und fuer den naechsten ausdruecklich
  beauftragten Serverbuild vorgemerkt. Noch keine Umsetzung im Programm,
  keine Tests, kein neuer Build. Ausgeliefert bleibt da7932b6.
  Android und MeshCom bleiben eingestellt.

## Neuer Serverbuild freigegeben (31. Dezember 2026, abends)

- Nutzerauftrag "bau mal": die bisherige Build-Sperre fuer die zuletzt
  gesammelten Punkte ist aufgehoben. Ausgangsrevision 13964a27.
- Umfang: bestaetigte kompakte APRS-Logansicht mit schwarzen Trennlinien,
  About-Bereinigung und gemeinsames rotes Kleinbuchstaben-mod inklusive
  Login. Vorhandene Funk-/KISS-/Routing-Funktionen und Einstellungen erhalten.
- Upstream vor Beginn erneut geprueft: Main weiterhin bde16a17; neu sind
  offener GPS-Datum-PR #723 und Wetteralter-Issue #722. Keine dieser oder
  anderer unselektierter Aenderungen in diesen Build uebernehmen.
- Nur Linux ARM64 / Raspi, inklusive TXT-Installationsanleitung und
  Pruefsummen. Android-Workflows weiterhin disabled_manually, MeshCom aus.
- Status: kompakte Logansicht implementiert. Lokal alle 621 Webtests und
  Web-Produktionsbuild bestanden. Browserpruefung mit Mock-API in Signal
  Light/Dark und graywolf bei 1540, 1280, 1120, 790 und 390 px: vollstaendige
  Tags, 1-px-schwarze Linien, keine Eintragsabstaende, unveraenderte Schrift,
  Sortierung und Paketinspektor. About-Bereinigung und gemeinsame mod-Grafik
  auf Haupt-/Loginseite ebenfalls geprueft. Kein Funk-/Hardwaretest.
  Nativer ARM64-Workflow folgt; noch kein neuer Build ausgeliefert.

## Serverbuild 290d26a9 abgeschlossen (31. Dezember 2026, abends)

- Quellrevision 290d26a938408b68ee7bdd6d3671edbdc592e525; nativer ARM64-
  Workflow 53034411815 / Job 164218424808 erfolgreich. Beide Programme
  v0.14.14-mod-290d26a9, Artefakt 18358880616, ZIP 11118988 Bytes.
- Enthalten: kompakte APRS-Logansicht mit duennen schwarzen Trennlinien
  ohne weisse Zwischenraeume, rotes Brush-mod in echten Kleinbuchstaben
  auf Hauptansicht und Login sowie die About-Bereinigung. Die vorherigen
  Vormerkungen / Build-Sperren fuer diese Punkte sind damit erledigt.
- Auf ARM64: zehn Go-Testpakete und 621 Webtests bestanden, Web-Produktions-
  build und beide Programme erfolgreich. Native Versionsgleichheit und
  Architekturen geprueft. Lokale Browserpruefung mit Mock-API siehe oben.
- ZIP SHA-256: b1694b773c26a53d98ccecb7fa49bd335bcdfa7ad95c16af6a347a938000dc71.
  ZIP-Digest mit GitHub abgeglichen; CRC, beide ELF64-AArch64-Header und
  enthaltene Binaer-Pruefsummen geprueft. Anleitung entspricht der Vorlage,
  Installationsblock besteht bash -n, Sicherungen getrennt in bin/ und data/.
- Gesichert unter /graywolf/Server-290d26a9: graywolf-mod-linux-arm64-go-rust.zip,
  INSTALL-Raspi-290d26a9.txt, sha256-binaries.txt, SHA256SUMS.txt und
  build-verification.json. Alle fuenf Library-Speicherungen erfolgreich,
  Identitaets-/Versionsmetadaten an den lokalen Dateien verifiziert.
- Upstream Main unveraendert bde16a17; neue #722 und #723 nicht integriert.
  Keine Backend-/Routing-Aenderungen gegenueber da7932b6. Kein Android-
  Build, MeshCom bleibt zurueckgenommen. Keine Funk-/Hardwarepruefung
  und noch keine bestaetigte Installation dieses neuen Builds.

## Verbindlicher Arbeitsablauf

1. Zu Beginn diese Projektakte und AGENTS.md lesen. Nicht aus einer
   alten Chat-Zusammenfassung allein auf den aktuellen Auftrag schliessen.
2. Jede neue, ersetzte oder zurueckgenommene Entscheidung hier sofort
   mit Datum festhalten; widersprechende alte Vorgaben sichtbar abloesen.
3. Vor einem Build kurz den Umfang nennen: Plattform, Quellrevision,
   ausgewaehlte Aenderungen und beizubehaltende Einstellungen. Eine vorhandene
   Freigabe nicht erneut erfragen; nur bei einem echten Widerspruch stoppen.
4. Builds nur auf ausdruecklichen Auftrag. Vor Start
   python3 scripts/check-build-scope.py server ausfuehren. Android ist gesperrt.
5. Vor einem angeforderten neuen Serverbuild upstream Main, relevante PRs
   und Issues pruefen. Neue Aenderungen nicht ohne Auswahl integrieren.
6. Nach der Arbeit Status aktualisieren: vorbereitet, getestet, gebaut,
   ausgeliefert und auf dem Nutzergeraet bestaetigt sind getrennte Zustaende.
7. Jede Auslieferung enthaelt eine .txt-Installationsanleitung und Pruefsummen;
   Backups trennen bin/ und data/. Keine Builds nur fuer Dokumentationspflege.

## Technische Sperren

Am 29. Dezember wurden im Fork rug1024/graywolf die Workflows android.yml
und android-legacy-update-sign.yml manuell deaktiviert. Nicht reaktivieren.
Die maschinenlesbare Buildrichtlinie steht in docs/build-policy.json.
Der ARM64-Workflow prueft sie vor dem Build. Diese Sperren ergaenzen
Arbeitsanweisungen; sie ersetzen keine aktuellen Nutzerentscheidungen.
