import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/design.kit/errors.dart' as errors;

void main() {
  group('Maybe.or', () {
    test('is the value of an Ok', () {
      const errors.Maybe<int> m = errors.Ok(5);
      expect(m.or(0), 5);
    });

    test('is the fallback for a Failed', () {
      const errors.Maybe<int> m = errors.Failed('nope');
      expect(m.or(0), 0);
    });
  });
}
