import 'dart:async';

import 'package:faker/faker.dart';
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'api.dart';

// data builders. kept apart from the api fakes below so the fakes read as the real api does.
class data {
  static Feed feed({String? id}) {
    final ts = faker.date.dateTimeBetween(DateTime(2000, 1, 1), DateTime.now());
    return Feed(
      id: id ?? faker.guid.guid(),
      createdAt: ts.toIso8601String(),
      updatedAt: ts.toIso8601String(),
      description: faker.lorem.sentence(),
      url: "https://${faker.internet.domainName()}/feed.xml",
    );
  }
}

class rss {
  static Future<FeedSearchResponse> search(FeedSearchRequest req, {List<httpx.Option> options = const []}) {
    return Future.syncValue(
      FeedSearchResponse(
        next: req,
        items: List.generate(3, (i) => data.feed(id: uuidx.withSuffix(i + 1))),
      ),
    );
  }

  static Future<FeedSearchResponse> empty(FeedSearchRequest req, {List<httpx.Option> options = const []}) {
    return Future.syncValue(FeedSearchResponse(next: req, items: []));
  }

  static FnSearch loading(Future<FeedSearchResponse> pending) {
    return (req, {options = const []}) => pending;
  }

  static FnSearch failure(Object cause) {
    return (req, {options = const []}) => Future.error(cause);
  }

  static Future<FeedCreateResponse> create(FeedCreateRequest req, {List<httpx.Option> options = const []}) {
    return Future.syncValue(FeedCreateResponse(feed: req.feed));
  }

  static Future<FeedCreateResponse> refresh(FeedCreateRequest req, {List<httpx.Option> options = const []}) {
    return Future.syncValue(FeedCreateResponse(feed: req.feed));
  }

  static Future<FeedDeleteResponse> delete(String id, {List<httpx.Option> options = const []}) {
    return Future.syncValue(FeedDeleteResponse(feed: data.feed(id: id)));
  }
}
