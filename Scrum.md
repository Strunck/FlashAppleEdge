# FlashApple

# Produkt Ziel
Minimierung der Risiken durch DCA-Lagerung. 

## Risiken 
- Gärung durch Unterschreitung der Sauerstoffgrenzen
- Verlust der Qualität

## Lösung
- Proaktive Fluoreszenz-Messung auf der Apfeloberfläche
- KI-gestützes Assistenzsystem
- Alamierung bei Gefahr von Qualitätsverlusten

# Produkt Backlog
|Id|Artifakt|Erledigt|
| ---| --- | --- |
|1| Montagearbeiten |09-2026|
|1.1| Installation der Walz-Sensoren |09-2026|
|1.2| Testen das Daten kommen |09-2026|
||    ||
|2| Assistensystem Software   |---|
|2.1| Konfiguration auf Basis von ini Datei    |09-2026|
|2.2| Auslesen der Sensoren mit Modbus    |09-2026|
||    ||
|2.3| Edge (Vor Ort Server) |---|
|2.3.1| Speichern in einer CSV-Datei    |09-2026|
|2.3.2| Speichern in Zeitreihendatenbank    |---|
|2.3.3| Software als Service installieren |---|
||    ||
|2.4| Speichern in Zentraler Datenbank    |---|
|2.4.1| Aufbereitung der Sensordaten für Pull-Basiertes Speichern|09-2026|
||    ||
|2.5| Cloud Server|---|
|2.5.1| Zeitreihendatenbank in Betrieb nehem |---|
|2.5.2| HTML Dashboards |---|
|2.5.3| Grafana Dashboards |---|
||    ||
|3| Benutzerinterface Lokal|---|
|3.1| Konfiguration aus Ini Datei anzeigen |09-2026|
|3.2| CSV Daten anzeigen |12-2026|
|3.3| Inbetriebnahme durchführen |---|
|3.3.1| Autogain, F-/Y-Messung, Werkseinstellung auslösen |---|
|3.3.2| Fehlermeldungen |---|
|3.3.3| Anleitung bei Fehlern |---|
||    ||
|4| Alarme |---|
|4.1| Störung der Internetverbindung Cloud-Edge   |---|
|4.2| Störung Cloud Server   |---|
|4.3| Störung Edge Server   |---|
|4.4| Störung Modbus Kommunikation zu den Sensoren |---|
|4.3| Alarmgruppen |---|
|4.3.1| Admins |---|
|4.3.2| Berater |---|
|4.3.3| Betreiber |---|
||    ||
|5| KI-Auswertung  |---|
|5.1|  F1,F2,Y1,Y2|---|
|5.2| Manuelles Festlegen der Grenzwerte F1,F2,Y1,Y2|---|
|5.3| Zusätzliche O2/CO2-Werte |---|
|5.4| Zusätzliche Temperatur-Werte |---|
|5.5| Sonstige Werte |---|

# Sprints
## 1.Sprint 16.12.2026 18:00 Uhr
### Backlog für diesen Sprint
- 3.2: CSV Daten anzeigen
- 3.3.1: Autogain, F-/Y-Messung, Werkseinstellung auslösen

### Increment

#### CSV Daten anzeigen 
Die letzten CSV Daten werden auf einer Seite angezeigt. **Fertig, wenn** die CSV auf dem lokalen Dashboard angezeigt werden.

#### Autogain, F-/Y-Messung, Werkseinstellung auslösen
Über Buttons werden die Aktionen getriggert. **Fertig, wenn** bei den vor Ort Tests keine Fehlermeldungen kommen.