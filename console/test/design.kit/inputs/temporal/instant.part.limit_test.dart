import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/design.kit/inputs/temporal/template.dart' as template;
import 'package:retrovibed/timex.dart' as timex;

void main() {
  group('InstantPart.limit', () {
    final d = DateTime(2027, 1, 15);

    test('takes what it shows', () {
      expect(const template.InstantPart(timex.Token(timex.Unit.year, '2006')).limit(d), 4);
      expect(const template.InstantPart(timex.Token(timex.Unit.month, '01')).limit(d), 2);
      expect(const template.InstantPart(timex.Token(timex.Unit.fraction, '000')).limit(d), 3);
    });
  });
}
