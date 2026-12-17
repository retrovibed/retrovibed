import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/media/api.dev.dart' as mediafake;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'api.dart';

// the fakes below share names with the real api, which is why they are plain classes
// referenced through a prefixed import.
class filesystem {
  static Future<FilesystemSearchResponse> search(
    FilesystemSearchRequest req, {
    String? host,
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(
      FilesystemSearchResponse(
        next: req,
        items: List.generate(5, (i) => mediafake.data.media(id: uuidx.withSuffix(i + 1))),
        breadcrumb: [],
      ),
    );
  }

  static Future<FilesystemSearchResponse> empty(
    FilesystemSearchRequest req, {
    String? host,
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(FilesystemSearchResponse(next: req, items: [], breadcrumb: []));
  }

  // never completes until pending does, for asserting on the loading state.
  static FnFilesystemSearch loading(Future<FilesystemSearchResponse> pending) {
    return (req, {host, options = const []}) => pending;
  }

  static FnFilesystemSearch failure(Object cause) {
    return (req, {host, options = const []}) => Future.error(cause);
  }

  static Future<FilesystemCreateResponse> create(
    FilesystemCreateRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(
      FilesystemCreateResponse(media: mediafake.data.media()..description = req.name),
    );
  }

  static Future<FilesystemMoveResponse> move(
    String id,
    FilesystemMoveRequest req, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(
      FilesystemMoveResponse(media: mediafake.data.media(id: id)..directoryId = req.directoryId),
    );
  }

  static Future<FilesystemDeleteResponse> delete(
    String id, {
    List<httpx.Option> options = const [],
  }) {
    return Future.syncValue(FilesystemDeleteResponse(media: mediafake.data.media(id: id)));
  }
}
