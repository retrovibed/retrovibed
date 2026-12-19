import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/timex.dart' as timex;

void main() {
  group('Layout.editable', () {
    test('is true for the numeric tokens', () {
      expect(timex.Layout(timex.Layout.datetimeMicro).editable, isTrue);
      expect(timex.Layout('3:4:5 pm').editable, isTrue);
    });

    test('is true for the sign', () {
      expect(timex.Layout('±15:04:05').editable, isTrue);
    });

    test('is false for names', () {
      expect(timex.Layout('Jan 02').editable, isFalse);
      expect(timex.Layout('Monday').editable, isFalse);
    });

    test('is false for the 2 digit year', () {
      expect(timex.Layout('06/01/02').editable, isFalse);
    });

    test('is false for a fraction that is not whole milli or microseconds', () {
      expect(timex.Layout('05.0000').editable, isFalse);
    });
  });
}
