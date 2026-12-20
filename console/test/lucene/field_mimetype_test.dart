import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/design.kit/errors.dart' as errors;
import 'package:retrovibed/lucene.dart' as lucene;

void main() {
  group('Mimetype', () {
    final field = lucene.Mimetype.auto('mimetype', (_) {});

    group('parse', () {
      test(
        'type and subtype',
        () => expect(field.parse('video/webm'), isA<errors.Ok>().having((o) => o.value, 'value', 'video/webm')),
      );
      test(
        'bare type',
        () => expect(field.parse('video'), isA<errors.Ok>().having((o) => o.value, 'value', 'video')),
      );
      test(
        'is lowercased',
        () => expect(field.parse('Video/WebM'), isA<errors.Ok>().having((o) => o.value, 'value', 'video/webm')),
      );
      test('empty is a failure', () => expect(field.parse(''), isA<errors.Failed>()));
      test('spaces are a failure', () => expect(field.parse('video /webm'), isA<errors.Failed>()));
    });

    group('suggestions', () {
      test('the exact match is first', () {
        final got = field.suggestions('video/webm');
        expect(got.first.completion, 'mimetype:video/webm');
      });
      test('a typo still finds it', () {
        final got = field.suggestions('vidoe/webm');
        expect(got.first.completion, 'mimetype:video/webm');
      });
      test('bare category is offered', () {
        expect(field.suggestions('aud').map((s) => s.label), contains('audio'));
      });
    });

    test('an empty partial keeps the order of the candidates', () {
      expect(field.suggestions('').map((s) => s.label).take(5), ['video', 'audio', 'image', 'video/mp4', 'video/webm']);
    });

    group('apply', () {
      test('sets the value from a term', () {
        var got = '';
        final f = lucene.Mimetype.auto('mimetype', (v) => got = v);
        f.apply(lucene.Term('mimetype', 'video/webm'));
        expect(got, 'video/webm');
      });
    });
  });
}
