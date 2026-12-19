import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/design.kit/errors.dart' as errors;
import 'package:retrovibed/lucene.dart' as lucene;

void main() {
  group('Number', () {
    final field = lucene.Number.auto('peers', 0, (_) {});

    test('parse plain number', () => expect(field.parse('5'), isA<errors.Ok>().having((o) => o.value, 'value', 5)));
    test(
      'parse with > operator stripped',
      () => expect(field.parse('>5'), isA<errors.Ok>().having((o) => o.value, 'value', 5)),
    );
    test(
      'parse with >= operator stripped',
      () => expect(field.parse('>=10'), isA<errors.Ok>().having((o) => o.value, 'value', 10)),
    );
    test(
      'parse float',
      () => expect(field.parse('3.14'), isA<errors.Ok>().having((o) => o.value, 'value', 3.14)),
    );
    test(
      'parse non-number is a failure',
      () => expect(field.parse('abc'), isA<errors.Failed>()),
    );

    test('apply from term sets setter', () {
      num? result;
      final f = lucene.Number.auto('peers', 0, (v) => result = v);
      f.apply(lucene.parse('peers:5').clauses.first.node);
      expect(result, 5);
    });
  });
}
