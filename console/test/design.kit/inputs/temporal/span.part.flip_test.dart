import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/design.kit/inputs/temporal/template.dart' as template;
import 'package:retrovibed/timex.dart' as timex;

void main() {
  group('SpanPart.flip', () {
    const sign = template.SpanPart(timex.Token(timex.Unit.sign, '±'), (null, null));

    test('flips the sign', () async {
      expect(await sign.flip(const Duration(hours: 1)), const Duration(hours: -1));
      expect(await sign.flip(const Duration(hours: -1)), const Duration(hours: 1));
    });

    test('leaves zero, it has no sign', () async {
      expect(await sign.flip(Duration.zero), Duration.zero);
    });
  });
}
