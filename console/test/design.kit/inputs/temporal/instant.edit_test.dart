import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/design.kit/inputs/temporal/template.dart' as template;
import 'package:retrovibed/timex.dart' as timex;

void main() {
  group('Instant.edit', () {
    final instant = template.Instant(timex.Layout(timex.Layout.datetime));

    test('starts from the local time', () {
      final v = DateTime.utc(2027, 1, 15, 12);
      expect(instant.edit(v), v.toLocal());
      expect(instant.edit(v).isUtc, isFalse);
    });

    test('starts never and always from the epoch', () {
      expect(instant.edit(timex.inf), DateTime.fromMillisecondsSinceEpoch(0));
      expect(instant.edit(timex.neginf), DateTime.fromMillisecondsSinceEpoch(0));
    });
  });
}
