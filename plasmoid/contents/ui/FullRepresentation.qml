// Copyright (c) Nicholas Fedor 2026 <nick@nickfedor.com>
// SPDX-License-Identifier: AGPL-3.0-or-later

pragma ComponentBehavior: Bound

import QtQuick
import QtQuick.Layouts
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PlasmaComponents3

// The popup, and the widget itself when it sits on the desktop.
//
// The design measures its padding from the popup's outer edge: 16 px at the
// sides, 8 px at the top, and 10 px at the bottom. Plasma's dialog frame
// already insets the content by smallSpacing, so the widget adds the rest.
Item {
    id: full

    required property UsageModel usage

    readonly property real sidePadding: Kirigami.Units.largeSpacing + Kirigami.Units.smallSpacing
    readonly property real topPadding: Kirigami.Units.smallSpacing
    readonly property real bottomPadding: Kirigami.Units.smallSpacing + 2

    implicitWidth: content.implicitWidth + sidePadding * 2
    implicitHeight: content.implicitHeight + topPadding + bottomPadding
    Layout.preferredWidth: Kirigami.Units.gridUnit * 22 + sidePadding * 2
    Layout.minimumWidth: Kirigami.Units.gridUnit * 16 + sidePadding * 2
    Layout.minimumHeight: implicitHeight
    Layout.preferredHeight: implicitHeight

    ColumnLayout {
        id: content

        anchors.fill: parent
        anchors.leftMargin: full.sidePadding
        anchors.rightMargin: full.sidePadding
        anchors.topMargin: full.topPadding
        anchors.bottomMargin: full.bottomPadding
        spacing: Kirigami.Units.largeSpacing

        RowLayout {
            Layout.fillWidth: true
            spacing: Kirigami.Units.largeSpacing

            Kirigami.Heading {
                level: 4
                text: i18n("AI usage")
                font.weight: Font.DemiBold
                textFormat: Text.PlainText
            }
            Item {
                Layout.fillWidth: true
            }
            PlasmaComponents3.ToolButton {
                icon.name: "view-refresh"
                display: PlasmaComponents3.AbstractButton.IconOnly
                text: i18nc("@action:button", "Refresh")
                onClicked: full.usage.requestRefresh()
                PlasmaComponents3.ToolTip.text: text
                PlasmaComponents3.ToolTip.visible: hovered
            }
            PlasmaComponents3.ToolButton {
                icon.name: "internet-web-browser-symbolic"
                display: PlasmaComponents3.AbstractButton.IconOnly
                visible: full.usage.claudeOn
                text: i18nc("@action:button", "Open the claude.ai usage page")
                onClicked: Qt.openUrlExternally("https://claude.ai/settings/usage")
                PlasmaComponents3.ToolTip.text: text
                PlasmaComponents3.ToolTip.visible: hovered
            }
        }

        Kirigami.Separator {
            Layout.fillWidth: true
        }

        // The sections scroll when there are more than fit: with three
        // providers the popup would otherwise outgrow the screen and be cut off.
        PlasmaComponents3.ScrollView {
            id: scroll

            // Room for the header, footer, and the popup's own frame.
            readonly property real maxHeight: Math.max(Kirigami.Units.gridUnit * 12,
                                                       Screen.desktopAvailableHeight * 0.75 - Kirigami.Units.gridUnit * 8)

            Layout.fillWidth: true
            Layout.fillHeight: true
            Layout.preferredHeight: Math.min(body.implicitHeight, maxHeight)
            Layout.minimumHeight: Math.min(body.implicitHeight, Kirigami.Units.gridUnit * 10)
            visible: !full.usage.emptyState
            contentWidth: availableWidth
            // The content always fits the width, so only the vertical bar is ever needed.
            PlasmaComponents3.ScrollBar.horizontal.policy: PlasmaComponents3.ScrollBar.AlwaysOff

            ColumnLayout {
                id: body
                width: scroll.availableWidth
                spacing: Kirigami.Units.largeSpacing + Kirigami.Units.smallSpacing

                // One section per provider. Keyed by count, so value changes never
                // rebuild the delegates, only a provider appearing or going away does.
                Repeater {
                    model: full.usage.sections.length
                    delegate: ColumnLayout {
                        id: section
                        required property int index
                        readonly property var info: full.usage.sections[index] ?? null
                        Layout.fillWidth: true
                        spacing: Kirigami.Units.largeSpacing

                        Kirigami.Separator {
                            Layout.fillWidth: true
                            visible: section.index > 0
                        }

                        RowLayout {
                            Layout.fillWidth: true
                            spacing: Kirigami.Units.largeSpacing

                            Kirigami.Icon {
                                Layout.preferredWidth: Kirigami.Units.iconSizes.smallMedium
                                Layout.preferredHeight: Kirigami.Units.iconSizes.smallMedium
                                source: section.info ? section.info.icon : ""
                                isMask: false
                            }
                            Kirigami.Heading {
                                level: 5
                                text: section.info ? section.info.title : ""
                                font.weight: Font.DemiBold
                                textFormat: Text.PlainText
                            }
                            Rectangle {
                                visible: section.info !== null && section.info.plan !== ""
                                implicitWidth: planLabel.implicitWidth + Kirigami.Units.largeSpacing * 2
                                implicitHeight: planLabel.implicitHeight + 2
                                radius: height / 2
                                color: "transparent"
                                border.width: 1
                                border.color: Qt.alpha(Kirigami.Theme.textColor, 0.2)

                                PlasmaComponents3.Label {
                                    id: planLabel
                                    anchors.centerIn: parent
                                    text: section.info ? section.info.plan : ""
                                    textFormat: Text.PlainText
                                    font: Kirigami.Theme.smallFont
                                    color: Kirigami.Theme.disabledTextColor
                                }
                            }
                            Item {
                                Layout.fillWidth: true
                            }
                        }

                        Repeater {
                            model: section.info ? section.info.rows.length : 0
                            delegate: BarDelegate {
                                id: delegate
                                required property int index
                                readonly property var row: section.info.rows[index] ?? null
                                Layout.fillWidth: true
                                opacity: full.usage.dimBars ? 0.6 : 1
                                iconSource: row ? row.icon : ""
                                label: row ? row.label : ""
                                percent: row ? row.percent : 0
                                percentText: row ? row.percentText : ""
                                level: row ? row.level : 0
                                leftText: row ? row.leftText : ""
                                rightText: row ? row.rightText : ""
                            }
                        }
                    }
                }
            }
        }

        ColumnLayout {
            Layout.fillWidth: true
            Layout.fillHeight: true
            Layout.minimumHeight: Kirigami.Units.gridUnit * 7
            visible: !!full.usage.emptyState
            spacing: Kirigami.Units.smallSpacing

            Item {
                Layout.fillHeight: true
            }
            PlasmaComponents3.Label {
                Layout.fillWidth: true
                horizontalAlignment: Text.AlignHCenter
                text: full.usage.emptyState ? full.usage.emptyState.title : ""
                textFormat: Text.PlainText
                font.weight: Font.DemiBold
                wrapMode: Text.Wrap
            }
            PlasmaComponents3.Label {
                Layout.fillWidth: true
                Layout.leftMargin: Kirigami.Units.gridUnit
                Layout.rightMargin: Kirigami.Units.gridUnit
                visible: text !== ""
                horizontalAlignment: Text.AlignHCenter
                text: full.usage.emptyState ? full.usage.emptyState.body : ""
                textFormat: Text.PlainText
                wrapMode: Text.Wrap
                font: Kirigami.Theme.smallFont
                color: Kirigami.Theme.disabledTextColor
            }
            PlasmaComponents3.Button {
                Layout.alignment: Qt.AlignHCenter
                Layout.topMargin: Kirigami.Units.smallSpacing
                visible: !!full.usage.emptyState && full.usage.emptyState.button !== ""
                text: full.usage.emptyState ? full.usage.emptyState.button : ""
                onClicked: full.usage.requestRefresh()
            }
            Item {
                Layout.fillHeight: true
            }
        }

        Kirigami.Separator {
            Layout.fillWidth: true
        }

        RowLayout {
            Layout.fillWidth: true
            spacing: Kirigami.Units.smallSpacing * 1.5

            Rectangle {
                implicitWidth: 6
                implicitHeight: 6
                radius: 3
                color: {
                    switch (full.usage.footerTone) {
                    case "positive": return Kirigami.Theme.positiveTextColor;
                    case "neutral": return Kirigami.Theme.neutralTextColor;
                    case "negative": return Kirigami.Theme.negativeTextColor;
                    }
                    return Kirigami.Theme.disabledTextColor;
                }
            }
            PlasmaComponents3.Label {
                Layout.fillWidth: true
                text: full.usage.footerText
                textFormat: Text.PlainText
                elide: Text.ElideRight
                font: Kirigami.Theme.smallFont
                color: Kirigami.Theme.disabledTextColor
            }
            PlasmaComponents3.Label {
                visible: text !== ""
                text: full.usage.footerRight
                textFormat: Text.PlainText
                font: Kirigami.Theme.smallFont
                color: Kirigami.Theme.disabledTextColor
            }
        }
    }
}
