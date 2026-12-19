import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/design.kit/errors.dart' as errors;

void main() {
  group('Maybe switch', () {
    test('an Ok exposes its value', () {
      const errors.Maybe<int> m = errors.Ok(5);

      final got = switch (m) {
        errors.Ok(:final value) => 'ok $value',
        errors.Failed() => 'failed',
      };

      expect(got, 'ok 5');
    });

    test('a Failed exposes what it carries', () {
      const errors.Maybe<int> m = errors.Failed('nope');

      final got = switch (m) {
        errors.Ok() => 'ok',
        errors.Failed(:final error) => 'failed $error',
      };

      expect(got, 'failed nope');
    });
  });
}
