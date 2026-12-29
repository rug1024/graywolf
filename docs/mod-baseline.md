# Verbindlicher Mod-Stand, 29. Dezember 2026

Diese Übersicht ist vor Änderungen und vor jeder Auslieferung zusammen mit
AGENTS.md zu lesen. Historische Gesprächsnotizen und alte Buildberichte können
inzwischen abgelöste Entscheidungen enthalten. Eine neue Änderung darf nicht
unbemerkt frühere bestätigte Funktionen, Einstellungen oder Korrekturen entfernen.

Die Karten-Kanalzuordnung samt Empfangsnetzfiltern ist am 29. Dezember
zurückgenommen worden. MeshCom wird nicht weiter eingebunden. Maßgeblich ist
[map-network-rollback.md](map-network-rollback.md); ältere Annahmen hierzu sind
abgelöst. Die vorbereitete Android-Verdichtung bleibt erhalten.

## Ausgeliefert und vorbereitet unterscheiden

- Raspi: Der Nutzer bestätigte `643c60ea`. Der weiter vorbereitete Serverstand
  `981c74fe` enthält zusätzlich die korrigierte Paketsuche. Ein Quellcommit ist
  kein Nachweis einer Installation auf dem Raspi.
- Android: Ausgeliefert ist `graywolf-mod-bd3d7f5-android-arm64-r2.apk`,
  28.513.752 Bytes, Quellstand `bd3d7f5`. Die 47-MB-Datei ist abgelöst.
- Die Android-Kompaktkorrektur ist nach dieser Auslieferung vorbereitet. Sie
  ist noch nicht in einer APK enthalten. Kein neuer Build ist dafür gestartet.
- Der Android-Zweig enthält den Serverstand `981c74fe` als Git-Vorfahren und
  die vorherige Android/BLE-Arbeit aus `graywolf-mod`. Die aktuellen
  Kompaktänderungen verändern keine Go-, Rust-, KISS- oder Firmwarelogik.

## Beibehaltene Entscheidungen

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
| KISS / #662 | Picker- und Reconnect-Korrekturen, Netzwerk-KISS, BLE und bestehende TX-Freigaben erhalten. | Übernommen in `b6cfca4`; eine verbundene KISS-Schnittstelle allein beweist weder TX-Freigabe noch Funkzustellung. |
| BLE-Verlauf | Importierte Nachrichten klar als „Vom Tracker“ markieren, deduplizieren und beim Import keinen erneuten Funk-ACK erzeugen. Live-KISS mit älterer Firmware erhalten. | `pkg/platformsvc`, `MessageBubble.svelte`, `tracker-history-test.md`; passende Tracker-Mailbox-Firmware und Hardwaretest nötig. PIN und Trackerdisplay nicht verändern. |
| Messages / Logs | Filter-/Löschen-Schaltflächen dürfen sich nicht überdecken. Tags vollständig und bei Bedarf umbrechend; vollständige Kanalnamen, Ch:/Dist:, ganze Entfernungen und lokale Zeit. | Aktueller PacketLogViewer aus #686 mit Tag-Korrektur; alte feste Spaltenbreiten und kombinierte DETAILS-Anordnung nicht zurückholen. |
| Paketsuche | Suchtext und Richtung vor dem Trefferlimit auf dem Server filtern; verzögerte Antworten dürfen neuere Auswahl nicht überschreiben. | `packetlog.Query`, `Logs.svelte`; im Android-Quellstand enthalten, nicht allein durch den alten Raspi-Build nachgewiesen. |
| Empfangsnetze / MeshCom | Zurückgenommen: keine Karten-Kanalzuordnung, Empfangsnetzfilter, MC-Badges oder LoRa-iGate-Klassifizierung. | Stationscache/History/API wieder auf Basis 6b8fcfca; alte reservierte Historyzeilen werden ohne Datenlöschung ausgeblendet. |
| Kartenfilter | Direct RX und RF Only sind zusätzliche einschränkende Filter. Bestehende Benutzerauswahl erhalten; bei frischer Konfiguration beide aus. | `layer-toggles-core.js`; der Nutzer bestätigte mehr Stationen nach Ausschalten von Direct RX. Kein daraus abgeleiteter Empfangsdefekt. |
| Themes / Schriften | Gelieferte Signal Light/Dark aus #685 einschließlich ihrer Fonts und Kartenschrift erhalten; andere gelieferte Paletten bleiben wählbar. | Private Signal/Signal Night/Neon-Themes und globale Inter-Overrides sind abgelöst; nur gespeicherte Theme-ID-Aliase bleiben. |
| Android-Dichte | Kompakte Android-Ansicht unabhängig von der Palette erhalten: 48px Navigation mit 44px Bedienflächen, keine doppelte Systemleistenreserve, kurze Titelabstände und dichtere Kanalboxen. | Aktuelle Korrektur nur für die native App im Telefonlayout. Die frühere Dashboard-Dichte war mit den privaten Themes geparkt worden; nicht die alten Theme-CSS-Dateien zurückholen. |
| Karte / OSM | Kanonisches OSM-Tileziel, metrische Darstellung, einheitenbewusster Maßstab, ursprünglicher Kompass, Karten-Service-Isolierung. | OSM-URL allein garantiert keine Behebung eines browserabhängigen Zugriffsblocks. Keine erneute Schrift-/Kompass-Neugestaltung. |
| Weitere Defaults | Radar aus ohne unnötiges Polling; Updateprüfungen standardmäßig aus, bei Aktivierung 24-Stunden-Takt; euro.aprs2.net, Großschreibung von Rufzeichen, Buildkennung und neueste Logeinträge zuerst erhalten. | Bereits gespeicherte Bedienereinstellungen nicht mit Standardwerten überschreiben. Startup/Reload können bei aktivierten Updateprüfungen weiterhin einen Abruf auslösen. |
| Modem / #689 | Begrenztes Warten auf abgeschlossene Wiedergabe und bestehende PTT-Fehlerbehandlung erhalten. | Quellcodeübernahme ersetzt keinen AIOC-/Funk-Hardwaretest. |

## Signierung und Auslieferung

Aktuelles Android-Zertifikat, SHA-256:
`e28600085bf0067f60e18f73594dca06a60b3902213cde56da9be8812ccc64c0`.
Der private Schlüssel und die separate Passwortdatei liegen dauerhaft unter
`/graywolf/Android-Signierung-2026-12-26` in den gespeicherten Dateien.
Die Rücksicherung wurde bytegenau verglichen und hat die ARM64-r2-APK signiert.
Vor Folgeupdates diese Sicherung verwenden und das tatsächliche APK-Zertifikat
prüfen. Bei fehlender Sicherung stoppen; keinen Ersatzschlüssel erzeugen.

Neue Builds nur nach ausdrücklichem Auftrag, Android bevorzugt nur ARM64.
Jede Auslieferung bekommt eine passende INSTALL.txt und Prüfsummen. Bei
Raspi-Sicherungen getrennte bin/- und data/-Ordner verwenden. Android-Updates
mit dem gesicherten Schlüssel erhalten die vorhandene Installation; eine
erneute Deinstallation ist kein regulärer Updateweg.

Rufzeichen, Hostadressen, KISS-Ports, Funkkanäle, TX-Freigaben, Filter und
andere Laufzeiteinstellungen werden durch diese Quellkorrektur nicht geändert.
Der Zugriff auf Quellcode belegt nicht den aktuellen Inhalt der Gerätedatenbank.

## Prüfstand und offene Geräteprüfung

Historischer Prüfstand vor dem Rückbau: 628 Webtests waren nach der Android-Kompaktkorrektur erfolgreich; die fünf
geänderten Svelte-Komponenten kompilieren ohne Warnungen. Theme- und Fontdateien
stimmen weiterhin mit dem übernommenen Serverstand überein. Backend, Modem,
Firmware und native Android-Dateien wurden für die Kompaktkorrektur nicht
verändert. Der bereits ausgelieferte Quellstand bd3d7f5 hat seine Go-,
Bridge-, ausgewählten Android-Tests und den Release-APK-Build bestanden.

Offen bleiben die Sichtprüfung auf dem Android-Gerät und tatsächlicher
KISS-Empfang/-Versand. BLE-Verlauf benötigt zusätzlich die passende Firmware
und den beschriebenen Mailbox-Test. Diese Punkte nicht als erledigt ausweisen.

Nach dem Rückbau bestehen auf dem Serverzweig 611 verbleibende Webtests und
Go-Tests für Stationscache, History, Web-API, App und Packetlog. Die gelöschten
Empfangsnetz-Tests betreffen die zurückgenommene Funktion. Der neue
History-Kompatibilitätstest deckt die vorhandene erweiterte SQLite-Struktur ab.
Auch auf dem Android-Zweig bestehen 611 Webtests und die betroffenen Go-Tests
für History, Stationscache, Web-API und App. Die sechs betroffenen
Svelte-Komponenten kompilieren. Eine neue APK wurde noch nicht gebaut.
