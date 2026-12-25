import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:flutter/widget_previews.dart';
import 'package:retrovibed/downloads/downloading.scope.dart';
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/timex.dart' as timex;

// enough items to overflow even very wide windows, so horizontal scrolling is testable.
const _count = 40;

Widget _card(int i) {
  return Container(
    width: 160,
    alignment: Alignment.center,
    color: Colors.primaries[i % Colors.primaries.length].withValues(alpha: 0.4),
    child: Text('item $i'),
  );
}

// scroll with the wheel, drag, or arrow keys once focused.
@Preview(name: 'Carousel')
Widget carousel() {
  return Material(
    child: ds.Carousel(
      title: const Text('Continue'),
      constraints: BoxConstraints.tightForFinite(height: 256),
      items: List.generate(_count, _card),
    ),
  );
}

// tap an item to fail it, tap the error to dismiss.
@Preview(name: 'Carousel - tap error')
Widget carouselTapError() {
  Widget cause = ds.Cause.zero;

  return Material(
    child: StatefulBuilder(
      builder: (context, setState) {
        return ds.Carousel(
          title: const Text('Continue'),
          constraints: BoxConstraints.tightForFinite(height: 256),
          cause: cause,
          items: List.generate(
            _count,
            (i) => GestureDetector(
              onTap: () => setState(
                () => cause = ds.errors.cause.text(
                  'failed to open item $i',
                  onTap: () => setState(() => cause = ds.Cause.zero),
                ),
              ),
              child: _card(i),
            ),
          ),
        );
      },
    ),
  );
}

// the info styled error, shown in place of the items.
@Preview(name: 'Carousel - permission error')
Widget carouselPermission() {
  return Material(
    child: ds.Carousel(
      title: const Text('Continue'),
      constraints: BoxConstraints.tightForFinite(height: 256),
      cause: ds.errors.cause.unauthorized('forbidden'),
      items: List.generate(_count, _card),
    ),
  );
}

@Preview(name: 'Carousel - empty')
Widget carouselEmpty() {
  return Material(
    child: ds.Carousel(
      title: const Text('Continue'),
      constraints: BoxConstraints.tightForFinite(height: 256),
      empty: Text('Media you watch will appear here', style: TextStyle(color: Colors.grey)),
      items: const [],
    ),
  );
}

@Preview(name: 'Carousel - loading')
Widget carouselLoading() {
  return Material(
    child: ds.Carousel(
      title: const Text('Continue'),
      constraints: BoxConstraints.tightForFinite(height: 256),
      loading: true,
      items: const [],
    ),
  );
}

@Preview(name: 'Search Tray')
Widget searchtrays() {
  return Column(
    children: [
      ds.SearchTray(
        current: ds.Int64(0),
        empty: false,
        onSubmitted: (i) async {
          print("search tray: ${i}");
        },
        next: (i) => print("search tray next: ${i}"),
      ),
      ds.SearchTray(
        current: ds.Int64(0),
        disabled: true,
        empty: false,
        next: (i) => print("search tray next: ${i}"),
        onSubmitted: (i) async {
          print("search tray disabled: ${i}");
        },
      ),
    ],
  );
}

@Preview(name: 'Temporal Instance')
Widget temporalInstance() {
  DateTime value = DateTime.utc(2027, 1, 15, 13, 30, 45, 123, 456);

  return Material(
    child: StatefulBuilder(
      builder: (context, setState) {
        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            ds.inputs.temporal.Instance(
              value: value,
              onChanged: (v) => setState(() => value = v),
              onFocus: (v) => print("temporal instance focus: $v"),
            ),
            ds.inputs.temporal.Instance(
              value: value,
              onChanged: (v) => setState(() => value = v),
              onFocus: (v) => print("temporal instance focus: $v"),
            ),
            ds.inputs.temporal.Instance(
              value: value,
              onChanged: (v) => setState(() => value = v),
              onFocus: (v) => print("temporal instance focus: $v"),
              layout: '05:04:15 02/01/2006',
            ),
            ds.inputs.temporal.Instance(
              value: value,
              onChanged: (v) => setState(() => value = v),
              onFocus: (v) => print("temporal instance focus: $v"),
              layout: '05:04:15 02/01/2006',
            ),
            ds.inputs.temporal.Instance(
              value: value,
              onChanged: (v) => setState(() => value = v),
              onFocus: (v) => print("temporal instance focus: $v"),
            ),
            ds.inputs.temporal.Instance(
              value: value,
              onChanged: (v) => setState(() => value = v),
              layout: '2006',
            ),
            ds.inputs.temporal.Instance(
              value: value,
              onChanged: (v) => setState(() => value = v),
              layout: '2006/01',
            ),
            ds.inputs.temporal.Instance(
              value: timex.iso8601("2027-03-20T08:00:00Z"),
              onChanged: (v) => print("iso8601 changed: $v"),
            ),
            ds.inputs.temporal.Instance(value: timex.iso8601(""), onChanged: (v) => print("neginf changed: $v")),
            ds.inputs.temporal.Instance(value: timex.iso8601("garbage")),
          ],
        );
      },
    ),
  );
}

@Preview(name: 'Temporal Duration')
Widget temporalDuration() {
  Duration value = const Duration(hours: 26, minutes: 30, seconds: 45, milliseconds: 123, microseconds: 456);

  return Material(
    child: StatefulBuilder(
      builder: (context, setState) {
        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            ds.inputs.temporal.Duration(value: value, onChanged: (v) => setState(() => value = v)),
            ds.inputs.temporal.Duration(
              value: value,
              layout: '±15:04:05.000',
              onChanged: (v) => setState(() => value = v),
            ),
            ds.inputs.temporal.Duration(
              value: value,
              layout: '±15:04:05.000',
              onChanged: (v) => setState(() => value = v),
            ),
            ds.inputs.temporal.Duration(
              value: value,
              layout: '02d 15h 04m 05s',
              onChanged: (v) => setState(() => value = v),
            ),
            ds.inputs.temporal.Duration(
              value: value,
              layout: '02d 15h 04m 05s',
              onChanged: (v) => setState(() => value = v),
            ),
            ds.inputs.temporal.Duration(
              value: -value,
              layout: '±15:04:05',
              onChanged: (v) => setState(() => value = v),
            ),
          ],
        );
      },
    ),
  );
}

@Preview(name: 'Temporal Calendar')
Widget temporalCalendar() {
  DateTime value = DateTime.utc(2027, 1, 15, 13, 30, 45);

  return Material(
    child: StatefulBuilder(
      builder: (context, setState) {
        return Column(
          children: [
            ds.inputs.temporal.Calendar(value: value, onChanged: (v) => setState(() => value = v)),
            ds.inputs.temporal.Calendar(
              value: value,
              layout: '2006/01/02 15:04:05',
              onChanged: (v) => setState(() => value = v),
            ),
            ds.inputs.temporal.Calendar(value: timex.neginf, onChanged: (v) => print("calendar changed: $v")),
          ],
        );
      },
    ),
  );
}

@Preview(name: 'Temporal Range Calendar')
Widget temporalRangeCalendar() {
  timex.Range value = timex.Range(DateTime.utc(2027, 1, 15, 8), DateTime.utc(2027, 3, 20, 17, 30));

  return Material(
    child: StatefulBuilder(
      builder: (context, setState) {
        return ds.inputs.temporal.RangeCalendar(value: value, onChanged: (v) => setState(() => value = v));
      },
    ),
  );
}

@Preview(name: 'Temporal Range')
Widget temporalRange() {
  timex.Range value = timex.Range(DateTime.utc(2027, 1, 15, 8), DateTime.utc(2027, 3, 20, 17, 30));

  return Material(
    child: StatefulBuilder(
      builder: (context, setState) {
        return Column(
          children: [
            ds.inputs.temporal.Range(value: value, onChanged: (v) => setState(() => value = v)),
            ds.inputs.temporal.Range(value: value, layout: '2006/01/02', onChanged: (v) => setState(() => value = v)),
          ],
        );
      },
    ),
  );
}

@Preview(name: 'Transfers Icon')
Widget transfersIcon() {
  return Material(
    child: Row(
      children: [
        for (final p in [0.0, 0.25, 0.5, 0.75, 1.0])
          SizedBox(width: 48, height: 48, child: ds.transfers.Icon(tooltip: '${(p * 100).toInt()}%', percentage: p)),
      ],
    ),
  );
}

@Preview(name: 'Transfers Row')
Widget transfersRow() {
  return Material(
    child: Column(
      children: [
        ds.transfers.Row(name: 'queued.iso'),
        ds.transfers.Row(name: 'in.progress.iso', percentage: 0.42, rate: 3 * 1024 * 1024, peers: 12),
        ds.transfers.Row(name: 'unknown.peers.iso', percentage: 0.8, rate: 512 * 1024),
        ds.transfers.Row(name: 'complete.iso', percentage: 1.0, peers: 3),
      ],
    ),
  );
}

// press the button: spinner while the "request" is pending, then the fake daemon reports progress from 0 to 100%.
// the button follows downloads through context.downloading, backed here by the fake media api.
@Preview(name: 'Transfers Button')
Widget transfersButton() {
  return media.ScopeMedia.fake(
    DownloadingScope(
      Material(
        child: ds.transfers.Button(
          tooltip: 'download',
          percentage: (d) => d.downloaded.toInt() / d.bytes.toInt(),
          onPressed: () => Future.delayed(
            const Duration(seconds: 1),
            () => media.Download(media: media.Media(id: 'preview')),
          ),
        ),
      ),
    ),
  );
}

// press the button: the request fails, a snackbar is shown and the button stays idle.
@Preview(name: 'Transfers Button - error')
Widget transfersButtonError() {
  return media.ScopeMedia.fake(
    DownloadingScope(
      Material(
        child: ds.transfers.Button(
          tooltip: 'download',
          percentage: (d) => 0.0,
          onPressed: () => Future.delayed(const Duration(seconds: 1), () => throw 'failed to start the download'),
        ),
      ),
    ),
  );
}

Widget _compactingMenuBtn(String label, IconData icon) =>
    IconButton(tooltip: label, onPressed: () => print('compacting menu: $label'), icon: Icon(icon));

Widget _compactingMenuInput() => const TextField(decoration: InputDecoration(hintText: 'input', isDense: true));

// the callsite owns right alignment of the menu button:
// - _compactingMenuFillVisible pushes it right in the closed row when nothing else expands.
// - _compactingMenuFillOverflow is an unpinned Spacer, so it lands in the overflow items and pushes it right in the open row.
// both are only added when compact so the default row is unchanged.
Widget _compactingMenuFillVisible() => ds.CompactingMenu.expanded(const SizedBox.shrink());
Widget _compactingMenuFillOverflow() => const Spacer();

// each case builds fresh children so every CompactingMenu gets its own widget instances.
final Map<String, List<Widget> Function(bool compact)> _compactingMenuCases = {
  // compact: tap the menu button, the row swaps to btn3/btn4 and the button is highlighted.
  'standard': (compact) => [
    ds.CompactingMenu.pinned(_compactingMenuBtn('btn1', Icons.home)),
    ds.CompactingMenu.expanded(_compactingMenuInput()),
    ds.CompactingMenu.pinned(_compactingMenuBtn('btn2', Icons.search)),
    _compactingMenuBtn('btn3', Icons.add),
    _compactingMenuBtn('btn4', Icons.delete),
    if (compact) _compactingMenuFillOverflow(),
  ],
  // no expanded child: fillers push the menu button right in both states.
  'no expanded': (compact) => [
    ds.CompactingMenu.pinned(_compactingMenuBtn('btn1', Icons.home)),
    ds.CompactingMenu.pinned(_compactingMenuBtn('btn2', Icons.search)),
    if (compact) _compactingMenuFillVisible(),
    _compactingMenuBtn('btn3', Icons.add),
    _compactingMenuBtn('btn4', Icons.delete),
    if (compact) _compactingMenuFillOverflow(),
  ],
  // everything pinned: compact renders like default, no menu button.
  // no overflow filler here: it would count as an overflow item and make the menu button appear.
  'no overflow': (compact) => [
    ds.CompactingMenu.pinned(_compactingMenuBtn('btn1', Icons.home)),
    ds.CompactingMenu.expanded(_compactingMenuInput()),
    ds.CompactingMenu.pinned(_compactingMenuBtn('btn2', Icons.search)),
  ],
  // nothing pinned: compact closed shows only the menu button, open shows all items.
  'no pinned': (compact) => [
    if (compact) _compactingMenuFillVisible(),
    _compactingMenuBtn('btn1', Icons.home),
    _compactingMenuBtn('btn2', Icons.search),
    _compactingMenuBtn('btn3', Icons.add),
    _compactingMenuBtn('btn4', Icons.delete),
    if (compact) _compactingMenuFillOverflow(),
  ],
  'single overflow': (compact) => [
    ds.CompactingMenu.expanded(_compactingMenuInput()),
    _compactingMenuBtn('btn1', Icons.add),
    if (compact) _compactingMenuFillOverflow(),
  ],
  // renders nothing, no menu button.
  'empty': (compact) => const [],
  // overflow items exceed the width when swapped in: expect overflow stripes (known limitation).
  'many overflow': (compact) => [
    ds.CompactingMenu.expanded(_compactingMenuInput()),
    for (final (i, icon) in [
      Icons.add,
      Icons.delete,
      Icons.edit,
      Icons.share,
      Icons.copy,
      Icons.download,
      Icons.upload,
      Icons.star,
    ].indexed)
      _compactingMenuBtn('btn$i', icon),
    if (compact) _compactingMenuFillOverflow(),
  ],
  // mirrors lib/community/list.display.item.subscriber.dart: expanded detail + pinned action + overflow.
  'text detail': (compact) => [
    ds.CompactingMenu.expanded(
      const Text('a long community description that should ellipsize', overflow: TextOverflow.ellipsis),
    ),
    ds.CompactingMenu.pinned(_compactingMenuBtn('subscribe', Icons.notifications)),
    _compactingMenuBtn('edit', Icons.edit),
    _compactingMenuBtn('delete', Icons.delete),
    if (compact) _compactingMenuFillOverflow(),
  ],
};

// pick a case and toggle compact mode; only the selected configuration is rendered.
@Preview(name: 'Compacting Menu')
Widget compactingMenu() {
  String selected = _compactingMenuCases.keys.first;
  bool compact = true;
  bool customIcon = false;

  return Material(
    child: StatefulBuilder(
      builder: (context, setState) {
        final theme = Theme.of(context);
        final defaults = ds.Defaults.of(context);
        final children = _compactingMenuCases[selected]!;

        return SizedBox(
          width: 360,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            spacing: 8,
            children: [
              Wrap(
                spacing: 4,
                runSpacing: 4,
                children: [
                  for (final name in _compactingMenuCases.keys)
                    ChoiceChip(
                      label: Text(name),
                      selected: name == selected,
                      onSelected: (_) => setState(() => selected = name),
                    ),
                ],
              ),
              SwitchListTile(
                dense: true,
                title: const Text('compact'),
                value: compact,
                onChanged: (v) => setState(() => compact = v),
              ),
              SwitchListTile(
                dense: true,
                title: const Text('custom icon'),
                value: customIcon,
                onChanged: (v) => setState(() => customIcon = v),
              ),
              const Divider(),
              Theme(
                data: theme.copyWith(extensions: [defaults.copyWith(isCompact: compact)]),
                child: ds.CompactingMenu(
                  // reset the open state whenever the configuration changes.
                  key: ValueKey((selected, compact, customIcon)),
                  children(compact),
                  icon: customIcon ? const Icon(Icons.tune) : const Icon(Icons.more_vert),
                ),
              ),
            ],
          ),
        );
      },
    ),
  );
}
