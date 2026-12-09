// upupa_dart/test/v077_alignment_test.dart
import 'dart:convert';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:test/test.dart';
import 'package:upupa_dart/upupa_dart.dart';

void main() {
  group('v0.7.7 SDK alignment tests', () {
    test(
      'RecordService.getList and getOne pass expand and use /api/v1',
      () async {
        final seenUris = <Uri>[];

        final mockClient = MockClient((request) async {
          seenUris.add(request.url);
          if (request.method == 'GET' &&
              request.url.path.endsWith('/records')) {
            return http.Response(
              jsonEncode([
                {'id': 'rec_1', 'collectionId': 'posts', 'title': 'Hello'},
              ]),
              200,
              headers: {'content-type': 'application/json'},
            );
          }
          if (request.method == 'GET' &&
              request.url.path.endsWith('/records/rec_1')) {
            return http.Response(
              jsonEncode({
                'id': 'rec_1',
                'collectionId': 'posts',
                'title': 'Hello',
              }),
              200,
              headers: {'content-type': 'application/json'},
            );
          }
          return http.Response(jsonEncode({'error': 'not found'}), 404);
        });

        final client = UpupaClient(
          'http://localhost:8080',
          httpClient: mockClient,
        );

        final list = await client.records.getList(
          'posts',
          filter: 'active=true',
          sort: '-created',
          expand: 'author',
        );
        expect(list.length, 1);
        expect(seenUris.first.path, '/api/v1/collections/posts/records');
        expect(seenUris.first.queryParameters['expand'], 'author');

        final one = await client.records.getOne(
          'posts',
          'rec_1',
          expand: 'author',
        );
        expect(one.id, 'rec_1');
        expect(seenUris.last.path, '/api/v1/collections/posts/records/rec_1');
        expect(seenUris.last.queryParameters['expand'], 'author');

        client.dispose();
      },
    );

    test(
      'RecordService.update uses PATCH and batch posts to /records/batch',
      () async {
        final methods = <String>[];
        final paths = <String>[];

        final mockClient = MockClient((request) async {
          methods.add(request.method);
          paths.add(request.url.path);

          if (request.method == 'PATCH') {
            return http.Response(
              jsonEncode({
                'id': 'rec_1',
                'collectionId': 'posts',
                'title': 'Updated',
              }),
              200,
              headers: {'content-type': 'application/json'},
            );
          }
          if (request.method == 'POST' &&
              request.url.path.endsWith('/records/batch')) {
            return http.Response(
              jsonEncode({'status': 'ok'}),
              200,
              headers: {'content-type': 'application/json'},
            );
          }
          return http.Response(jsonEncode({'error': 'bad request'}), 400);
        });

        final client = UpupaClient(
          'http://localhost:8080',
          httpClient: mockClient,
        );

        final updated = await client.records.update('posts', 'rec_1', {
          'title': 'Updated',
        });
        expect(updated.id, 'rec_1');
        expect(methods[0], 'PATCH');
        expect(paths[0], '/api/v1/collections/posts/records/rec_1');

        final batchResult = await client.records.batch('posts', [
          {
            'method': 'create',
            'body': {'title': 'Item 1'},
          },
        ]);
        expect(batchResult, isNotNull);
        expect(methods[1], 'POST');
        expect(paths[1], '/api/v1/collections/posts/records/batch');

        client.dispose();
      },
    );

    test(
      'CollectionService uses /api/v1/collections and PATCH for updateSchema',
      () async {
        final calls = <String>[];

        final mockClient = MockClient((request) async {
          calls.add('${request.method} ${request.url.path}');
          if (request.method == 'GET' &&
              request.url.path == '/api/v1/collections') {
            return http.Response(
              jsonEncode([
                {'id': 'col_1', 'name': 'posts', 'type': 'base', 'schema': []},
              ]),
              200,
              headers: {'content-type': 'application/json'},
            );
          }
          if (request.method == 'PATCH' &&
              request.url.path == '/api/v1/collections/posts') {
            return http.Response(
              jsonEncode({
                'id': 'col_1',
                'name': 'posts',
                'type': 'base',
                'schema': [],
              }),
              200,
              headers: {'content-type': 'application/json'},
            );
          }
          return http.Response(jsonEncode({'error': 'not found'}), 404);
        });

        final client = UpupaClient(
          'http://localhost:8080',
          httpClient: mockClient,
        );

        final cols = await client.collections.getCollections();
        expect(cols.length, 1);
        expect(calls[0], 'GET /api/v1/collections');

        await client.collections.updateSchema('posts', []);
        expect(calls[1], 'PATCH /api/v1/collections/posts');

        client.dispose();
      },
    );

    test('AuthService login saves token and calls /api/v1/login', () async {
      Uri? loginUri;

      final mockClient = MockClient((request) async {
        loginUri = request.url;
        return http.Response(
          jsonEncode({
            'token': 'jwt_test_token',
            'refresh_token': 'refresh_test_token',
            'record': {'id': 'u_1', 'email': 'a@b.com'},
          }),
          200,
          headers: {'content-type': 'application/json'},
        );
      });

      final client = UpupaClient(
        'http://localhost:8080',
        httpClient: mockClient,
      );
      await client.auth.login('a@b.com', 'secret123');

      expect(loginUri?.path, '/api/v1/login');
      expect(client.authStore.token, 'jwt_test_token');
      expect(client.authStore.isValid, isTrue);

      client.dispose();
    });
  });
}
