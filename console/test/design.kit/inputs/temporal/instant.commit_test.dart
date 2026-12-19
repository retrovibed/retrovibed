import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/design.kit/inputs/temporal/template.dart' as template;
import 'package:retrovibed/timex.dart' as timex;

void main() {
  group('Instant.commit', () {
    test('reports utc', () {
      final instant = template.Instant(timex.Layout(timex.Layout.datetime));
      final local = DateTime(2027, 1, 15, 8, 30);
      expect(instant.commit(local), local.toUtc());
      expect(instant.commit(local).isUtc, isTrue);
    });
  });
}
