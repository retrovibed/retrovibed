import 'package:material_ui/material_ui.dart';
import 'package:flutter/widget_previews.dart';
import 'package:retrovibed/lucene.dart' as lucene;
import 'package:retrovibed/timex.dart' as timex;

// type @ for the filters, one of each field: mode, boolean, number, elapsed, mimetype, timestamp and date range.
// the mode and boolean complete at the colon, the timestamp and the date range open their input below the query.
@Preview(name: 'Lucene Queryer')
Widget queryer() {
  bool mode = false;
  bool hidden = false;
  num size = 0;
  Duration elapsed = Duration.zero;
  String mimetype = '';
  DateTime after = timex.neginf;
  timex.Range between = timex.Range(timex.neginf, timex.inf);
  final controller = lucene.QueryController();

  return Material(
    child: StatefulBuilder(
      builder: (context, setState) {
        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            lucene.Queryer(
              (q) => print("lucene query: $q"),
              [
                lucene.Mode.auto('mode', false, (v) => setState(() => mode = v)),
                lucene.Boolean.auto('hidden', false, (v) => setState(() => hidden = v)),
                lucene.Number.auto('size', 0, (v) => setState(() => size = v)),
                lucene.Elapsed.auto('elapsed', Duration.zero, (v) => setState(() => elapsed = v)),
                lucene.Mimetype.auto('mimetype', (v) => setState(() => mimetype = v)),
                lucene.Timestamp.auto('after', timex.neginf, (v) => setState(() => after = v)),
                lucene.DateRange.auto(
                  'between',
                  timex.Range(timex.neginf, timex.inf),
                  (v) => setState(() => between = v),
                ),
              ],
              controller: controller,
              autofocus: true,
            ),
            Text('mode: $mode'),
            Text('hidden: $hidden'),
            Text('size: $size'),
            Text('elapsed: $elapsed'),
            Text('mimetype: $mimetype'),
            Text('after: ${after.toIso8601String()}'),
            Text('between: ${between.begin.toIso8601String()} to ${between.end.toIso8601String()}'),
          ],
        );
      },
    ),
  );
}
