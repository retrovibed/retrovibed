import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/design.kit/errors.dart' as errors;
import 'package:retrovibed/lucene.dart' as lucene;
import 'package:retrovibed/lucene/parser.results.dart';
import 'package:retrovibed/lucene/parser.states.dart';
import 'package:retrovibed/lucene/suggestion.list.dart';

void main() {
  group('Genre', () {
    final field = lucene.Genre.auto('genre', (_) {}, options: lucene.musicGenres);

    group('parse', () {
      test(
        'uuid',
        () => expect(
          field.parse('fe9b2146-bb6a-45ba-ee3f-7e924693bf8f'),
          isA<errors.Ok>().having((o) => o.value, 'value', 'fe9b2146-bb6a-45ba-ee3f-7e924693bf8f'),
        ),
      );
      test(
        'name resolves to the uuid',
        () => expect(
          field.parse('Rock'),
          isA<errors.Ok>().having((o) => o.value, 'value', 'fe9b2146-bb6a-45ba-ee3f-7e924693bf8f'),
        ),
      );
      test('a genre of the other category is a failure', () => expect(field.parse('comedy'), isA<errors.Failed>()));
      test('unknown is a failure', () => expect(field.parse('nope'), isA<errors.Failed>()));
    });

    group('apply', () {
      test('sets the uuid', () {
        String result = '';
        final f = lucene.Genre.auto('genre', (v) => result = v, options: lucene.musicGenres);
        f.apply(lucene.parse('genre:jazz').clauses.first.node);
        expect(result, lucene.musicGenres['jazz']);
      });
    });

    group('several chips', () {
      test('each chip adds its genre and removing one only removes that genre', () {
        final selected = <String>{};
        final f = lucene.Genre.auto(
          'genre',
          (v) {
            if (v.isNotEmpty) selected.add(v);
          },
          options: lucene.musicGenres,
          remove: selected.remove,
        );
        final parser = Parser([f], (ctx, range, contents, {completed}) {}, GlobalKey<SuggestionListState>());

        final rock = ParserResultGenre(f.withCurrent(lucene.musicGenres['rock']!));
        final jazz = ParserResultGenre(f.withCurrent(lucene.musicGenres['jazz']!));
        rock.apply(parser);
        jazz.apply(parser);
        expect(selected, {lucene.musicGenres['rock'], lucene.musicGenres['jazz']});

        rock.reset(parser);
        expect(selected, {lucene.musicGenres['jazz']});
      });
    });

    group('suggestions', () {
      test('complete to the uuid, labelled by name', () {
        final s = field.suggestions('jaz').first;
        expect(s.label, 'jazz');
        expect(s.completion, 'genre:${lucene.musicGenres['jazz']}');
      });
    });

    test('genresFor', () {
      expect(lucene.genresFor('audio'), lucene.musicGenres);
      expect(lucene.genresFor('video'), lucene.videoGenres);
      expect(lucene.genresFor('image'), isEmpty);
    });
  });
}
