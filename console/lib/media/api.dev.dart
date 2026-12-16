import 'package:faker/faker.dart';
import 'package:retrovibed/fakerx.dart';
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'package:retrovibed/mimex.dart' as mimex;
import 'api.dart';

extension type const MediaNamespace(int _) {
  Media media({String? id}) {
    final ts = faker.date.dateTimeBetween(DateTime(2000, 1, 1), DateTime.now());
    return Media(
      id: id ?? faker.guid.guid(),
      createdAt: ts.toIso8601String(),
      updatedAt: ts.add(Duration(days: faker.randomGenerator.integer(10))).toIso8601String(),
      description: faker.internet.domainName(),
      mimetype: faker.randomGenerator.element([
        ...mimex.audios,
        ...mimex.images,
        ...mimex.videos,
      ]),
    );
  }
}

extension mediafake on media {
  static MediaNamespace get faked => const MediaNamespace(0);
}

extension type const DownloadNamespace(int _) {
  Download download({String? id}) {
    final bytes = faker.int64.random();
    return Download(
      media: const MediaNamespace(0).media(id: id),
      bytes: bytes,
      downloaded: faker.int64.random(max: bytes.toInt()),
    );
  }

  DownloadSearchResponse search(int count) {
    return DownloadSearchResponse(
      items: [
        download(id: uuidx.max())
          ..downloaded = faker.int64.fixed(75)
          ..bytes = faker.int64.fixed(100)
          ..initiatedAt = DateTime.now().toIso8601String()
          ..pausedAt = DateTime.now().toIso8601String(),
        download(id: uuidx.min())
          ..downloaded = faker.int64.fixed(100)
          ..bytes = faker.int64.fixed(100)
          ..completedAt = DateTime.now().toIso8601String(),
        ...List.generate(
          count,
          (i) => download(id: uuidx.withSuffix(i + 1)),
        ),
      ],
      next: DownloadSearchRequest(),
    );
  }
}

abstract final class download {
  DownloadNamespace get faked => const DownloadNamespace(0);
}
