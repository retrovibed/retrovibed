import 'package:faker/faker.dart';
// import 'package:retrovibed/fakerx.dart';
import 'package:retrovibed/mimex.dart' as mimex;
import 'api.dart';

extension type const CommunityNamespace(int _) {
  Community community({String? id}) {
    final ts = faker.date.dateTimeBetween(DateTime(2000, 1, 1), DateTime.now());
    return Community(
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

abstract final class community {
  CommunityNamespace get faked => const CommunityNamespace(0);
}
