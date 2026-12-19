import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/design.kit/errors.dart' as errors;
import 'package:retrovibed/lucene.dart' as lucene;
import 'package:retrovibed/timex.dart' as timex;

void main() {
  group('Timestamp', () {
    final field = lucene.Timestamp.auto('after', timex.neginf, (_) {});

    group('parse', () {
      test('a complete value is Ok', () {
        expect(
          field.parse('2026-01-15T08:00:00.000Z'),
          isA<errors.Ok>().having((o) => o.value, 'value', DateTime.utc(2026, 1, 15, 8)),
        );
      });

      test('a complete value shorter than the hint is Ok', () {
        expect(
          field.parse('2026-01-15T08:00:00Z'),
          isA<errors.Ok>().having((o) => o.value, 'value', DateTime.utc(2026, 1, 15, 8)),
        );
      });

      test('a partial value is Ok, the rest read from the hint', () {
        final parsed = field.parse('2026-01');

        expect(parsed, isA<errors.Ok>());
        final value = (parsed as errors.Ok<DateTime>).value.toLocal();
        expect([value.year, value.month], [2026, 1]);
      });

      test('a stray tail is Failed, with the valid part and its value', () {
        expect(
          field.parse('2026-01-15-'),
          isA<errors.Failed>().having(
            (f) => f.error,
            'error',
            isA<lucene.Invalid>()
                .having((i) => i.valid, 'valid', 10)
                .having((i) => (i.partial as DateTime).toLocal().day, 'partial day', 15),
          ),
        );
      });

      test('empty is Failed with nothing valid', () {
        expect(
          field.parse(''),
          isA<errors.Failed>().having(
            (f) => f.error,
            'error',
            isA<lucene.Invalid>().having((i) => i.valid, 'valid', 0),
          ),
        );
      });

      test('junk is Failed with nothing valid', () {
        expect(
          field.parse('abc'),
          isA<errors.Failed>().having(
            (f) => f.error,
            'error',
            isA<lucene.Invalid>().having((i) => i.valid, 'valid', 0),
          ),
        );
      });
    });

    group('hint', () {
      final today = DateTime.now();

      for (final (name, unset) in [('neginf', timex.neginf), ('inf', timex.inf)]) {
        test('$name is today at local midnight', () {
          final hint = DateTime.parse(lucene.Timestamp.auto('after', unset, (_) {}).hint);

          expect(hint.isUtc, isFalse);
          expect([hint.year, hint.month, hint.day], [today.year, today.month, today.day]);
          expect([hint.hour, hint.minute, hint.second, hint.millisecond, hint.microsecond], [0, 0, 0, 0, 0]);
        });
      }

      test('a value is itself in local time', () {
        final value = DateTime.utc(2026, 1, 15, 8, 30, 15, 123);
        final hint = lucene.Timestamp('after', value, timex.neginf, (_) {}).hint;

        expect(DateTime.parse(hint), value.toLocal());
      });

      test('a value has no zone and keeps its milliseconds', () {
        final hint = lucene.Timestamp('after', DateTime.utc(2026, 1, 15, 8, 30, 15, 123), timex.neginf, (_) {}).hint;

        expect(hint, isNot(endsWith('Z')));
        expect(hint, contains('.123'));
      });
    });
  });
}
