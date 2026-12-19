import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/design.kit/errors.dart' as errors;
import 'package:retrovibed/lucene.dart' as lucene;

void main() {
  group('Elapsed', () {
    final field = lucene.Elapsed.auto('runtime', Duration.zero, (_) {});

    group('parse', () {
      test(
        'minutes',
        () => expect(field.parse('PT90M'), isA<errors.Ok>().having((o) => o.value, 'value', Duration(minutes: 90))),
      );
      test(
        'hours',
        () => expect(field.parse('PT2H'), isA<errors.Ok>().having((o) => o.value, 'value', Duration(hours: 2))),
      );
      test(
        'hours and minutes',
        () => expect(
          field.parse('PT1H30M'),
          isA<errors.Ok>().having((o) => o.value, 'value', Duration(hours: 1, minutes: 30)),
        ),
      );
      test('empty is a failure', () => expect(field.parse(''), isA<errors.Failed>()));
      test('invalid is a failure', () => expect(field.parse('abc'), isA<errors.Failed>()));
    });

    group('suggestions', () {
      test('empty partial returns all presets', () {
        final s = field.suggestions('');
        expect(s, hasLength(4));
        expect(s.map((s) => s.label), containsAll(['30 min', '60 min', '90 min', '2 hours']));
      });

      test('partial filters by label', () {
        final s = field.suggestions('2');
        expect(s, hasLength(1));
        expect(s.first.label, '2 hours');
      });

      test('no match returns empty', () {
        expect(field.suggestions('xyz'), isEmpty);
      });

      test('completions are prefixed with field name', () {
        final s = field.suggestions('');
        expect(s.every((s) => s.completion.startsWith('runtime:')), isTrue);
      });

      test('completion round-trips through parse', () {
        for (final s in field.suggestions('')) {
          final raw = s.completion.substring(s.completion.indexOf(':') + 1);
          expect(
            field.parse(raw),
            isA<errors.Ok>().having((o) => o.value, 'value', isNot(Duration.zero)),
            reason: '${s.label} completion "$raw" did not parse to a non-zero Duration',
          );
        }
      });
    });
  });
}
