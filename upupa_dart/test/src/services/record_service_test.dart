// upupa_dart/test/src/services/record_service_test.dart
import 'dart:async';
import 'dart:convert';

import 'package:http/http.dart' as http;
import 'package:test/test.dart';
import 'package:upupa_dart/src/client.dart';
import 'package:upupa_dart/src/models/record.dart';
import 'package:upupa_dart/src/services/record_service.dart';

class _QueuedHttpClient extends http.BaseClient {
  final List<_RecordedRequest> requests = [];
  final List<http.Response> responses = [];

  void enqueue(int statusCode, Object body) {
    responses.add(
      http.Response(
        body is String ? body : jsonEncode(body),
        statusCode,
        headers: {'content-type': 'application/json'},
      ),
    );
  }

  @override
  Future<http.StreamedResponse> send(http.BaseRequest request) async {
    String? bodyText;
    if (request is http.Request) {
      bodyText = request.body;
    }
    requests.add(
      _RecordedRequest(
        method: request.method,
        uri: request.url,
        body: bodyText,
      ),
    );

    final next = responses.isNotEmpty
        ? responses.removeAt(0)
        : http.Response('{}', 200);

    return http.StreamedResponse(
      Stream.value(utf8.encode(next.body)),
      next.statusCode,
      headers: next.headers,
    );
  }
}

class _RecordedRequest {
  final String method;
  final Uri uri;
  final String? body;

  _RecordedRequest({
    required this.method,
    required this.uri,
    required this.body,
  });
}

void main() {
  group('RecordService', () {
    late _QueuedHttpClient httpClient;
    late UpupaClient client;
    late RecordService service;

    setUp(() {
      httpClient = _QueuedHttpClient();
      client = UpupaClient('http://localhost:8090', httpClient: httpClient);
      service = RecordService(client);
    });

    tearDown(() {
      client.dispose();
    });

    test('getList builds query parameters and parses List<Record>', () async {
      httpClient.enqueue(200, [
        {
          'id': 'rec_1',
          'collectionId': 'col_posts',
          'collectionName': 'posts',
          'data': {'title': 'First'},
        },
        {
          'id': 'rec_2',
          'collectionId': 'col_posts',
          'collectionName': 'posts',
          'data': {'title': 'Second'},
        },
      ]);

      final result = await service.getList(
        'posts',
        page: 2,
        perPage: 10,
        filter: 'published = true',
        sort: '-created',
        expand: 'author',
      );

      expect(result, hasLength(2));
      expect(result.first, isA<Record>());
      expect(result.first.id, 'rec_1');
      expect(result.first['title'], 'First');

      final req = httpClient.requests.single;
      expect(req.method, 'GET');
      expect(req.uri.path, '/api/v1/collections/posts/records');
      expect(req.uri.queryParameters, {
        'page': '2',
        'perPage': '10',
        'filter': 'published = true',
        'sort': '-created',
        'expand': 'author',
      });
    });

    test(
      'getList returns empty list when response payload is not a List',
      () async {
        httpClient.enqueue(200, {'items': []});

        final result = await service.getList('posts');
        expect(result, isEmpty);
      },
    );

    test('getOne fetches a single record with optional expand', () async {
      httpClient.enqueue(200, {
        'id': 'rec_42',
        'collectionId': 'col_posts',
        'data': {'title': 'Detail'},
      });

      final record = await service.getOne('posts', 'rec_42', expand: 'tags');

      expect(record.id, 'rec_42');
      expect(record['title'], 'Detail');

      final req = httpClient.requests.single;
      expect(req.method, 'GET');
      expect(req.uri.path, '/api/v1/collections/posts/records/rec_42');
      expect(req.uri.queryParameters['expand'], 'tags');
    });

    test('create sends POST and returns created Record', () async {
      httpClient.enqueue(201, {
        'id': 'rec_new',
        'collectionId': 'col_posts',
        'data': {'title': 'Created'},
      });

      final created = await service.create('posts', {'title': 'Created'});

      expect(created.id, 'rec_new');
      expect(created['title'], 'Created');

      final req = httpClient.requests.single;
      expect(req.method, 'POST');
      expect(req.uri.path, '/api/v1/collections/posts/records');
      expect(jsonDecode(req.body!), {'title': 'Created'});
    });

    test('update sends PATCH and returns updated Record', () async {
      httpClient.enqueue(200, {
        'id': 'rec_42',
        'collectionId': 'col_posts',
        'data': {'title': 'Updated'},
      });

      final updated = await service.update('posts', 'rec_42', {
        'title': 'Updated',
      });

      expect(updated.id, 'rec_42');
      expect(updated['title'], 'Updated');

      final req = httpClient.requests.single;
      expect(req.method, 'PATCH');
      expect(req.uri.path, '/api/v1/collections/posts/records/rec_42');
      expect(jsonDecode(req.body!), {'title': 'Updated'});
    });

    test('delete sends DELETE and completes on success', () async {
      httpClient.enqueue(204, '');

      await service.delete('posts', 'rec_42');

      final req = httpClient.requests.single;
      expect(req.method, 'DELETE');
      expect(req.uri.path, '/api/v1/collections/posts/records/rec_42');
    });

    test('batch sends operations payload to batch endpoint', () async {
      final ops = [
        {
          'method': 'create',
          'body': {'title': 'A'},
        },
        {'method': 'delete', 'id': 'rec_old'},
      ];
      httpClient.enqueue(200, {'status': 'ok', 'count': 2});

      final res = await service.batch('posts', ops);

      expect(res, {'status': 'ok', 'count': 2});

      final req = httpClient.requests.single;
      expect(req.method, 'POST');
      expect(req.uri.path, '/api/v1/collections/posts/records/batch');
      expect(jsonDecode(req.body!), {'operations': ops});
    });
  });
}
