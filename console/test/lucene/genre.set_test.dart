import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/lucene.dart' as lucene;

// the values must match retroapi/ddiscapi/genre.set_test.go
void main() {
  group('genreset', () {
    test('reads the layout of the backend', () {
      expect(lucene.genreset.slugs('00000000-0000-0000-0000-000000000000'), isEmpty);
      expect(lucene.genreset.slugs('00040000-0010-0490-0400-000004000008'), ['news']);
      expect(lucene.genreset.slugs('00042014-0010-0692-0c00-00000400a008'), ['news', 'news.business']);
      expect(lucene.genreset.slugs('00010088-020e-002c-e080-010000a40042'), ['rock', 'news.health', 'comedy']);
    });

    test('unusable values have no genres', () {
      expect(lucene.genreset.slugs(''), isEmpty);
      expect(lucene.genreset.slugs('derp'), isEmpty);
    });
  });
}
