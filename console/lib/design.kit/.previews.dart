import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:flutter/widget_previews.dart';
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/designkit.dart' as ds;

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
      items: List.generate(12, _card),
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
            12,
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
      items: List.generate(12, _card),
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
