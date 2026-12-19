import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/design.kit/inputs/temporal/template.dart' as template;
import 'package:retrovibed/timex.dart' as timex;

void main() {
  group('Instant.unbounded', () {
    final instant = template.Instant(timex.Layout(timex.Layout.datetime));

    test('is never for inf', () {
      expect(instant.unbounded(timex.inf), 'never');
    });

    test('is always for neginf', () {
      expect(instant.unbounded(timex.neginf), 'always');
    });

    test('is null for any other time', () {
      expect(instant.unbounded(DateTime.utc(2027, 1, 15)), isNull);
      expect(instant.unbounded(timex.epoch), isNull);
    });
  });
}
