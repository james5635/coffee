import { Injectable, inject } from '@angular/core';
import {
  ActiveLoginScreenImageDocument,
  ActiveLoginScreenImageQuery,
  DeleteLoginScreenImageDocument,
  DeleteLoginScreenImageMutation,
  LoginScreenImagesDocument,
  LoginScreenImagesQuery,
  SetActiveLoginScreenImageDocument,
  SetActiveLoginScreenImageMutation,
} from '../../graphql/generated/graphql';
import { AuthService } from './auth.service';
import { AuthStateService } from './auth-state.service';
import { GraphQLResponse, GraphQLService, graphQLErrorCode } from './graphql.service';

/** One login-screen backdrop image. */
export type LoginScreenImage = NonNullable<
  ActiveLoginScreenImageQuery['activeLoginScreenImage']
>;

/** The upload limit shared with the backend media service (BR-MEDIA-02). */
export const MAX_LOGIN_SCREEN_IMAGE_SIZE = 5 * 1024 * 1024;

/**
 * Login-screen backdrop images. Reads of the active image are public
 * (anonymous); management operations require the `login_screen.manage`
 * permission and are enforced by the backend.
 */
@Injectable({ providedIn: 'root' })
export class LoginScreenService {
  private readonly auth = inject(AuthService);
  private readonly graphql = inject(GraphQLService);
  private readonly authState = inject(AuthStateService);

  /** The active backdrop image, or `null` when none is set or the fetch fails. */
  async activeImage(): Promise<LoginScreenImage | null> {
    try {
      const response = await this.graphql.query<ActiveLoginScreenImageQuery>({
        query: ActiveLoginScreenImageDocument,
      });
      if (response.errors?.length) {
        return null;
      }
      return response.data?.activeLoginScreenImage ?? null;
    } catch {
      return null;
    }
  }

  /** Every uploaded login-screen image (admin only). */
  async list(): Promise<LoginScreenImage[]> {
    const response = await this.auth.query<LoginScreenImagesQuery>({
      query: LoginScreenImagesDocument,
    });
    const images = response.data?.loginScreenImages;
    if (!images || response.errors?.length) {
      throw new Error(this.errorMessage(response, 'load the login-screen images'));
    }
    return images;
  }

  /** Makes one image the active backdrop. */
  async setActive(id: string): Promise<LoginScreenImage> {
    const response = await this.auth.query<SetActiveLoginScreenImageMutation>({
      query: SetActiveLoginScreenImageDocument,
      variables: { id },
    });
    const image = response.data?.setActiveLoginScreenImage;
    if (!image || response.errors?.length) {
      throw new Error(this.errorMessage(response, 'set the active login-screen image'));
    }
    return image;
  }

  /** Deletes an image record and its stored object. */
  async delete(id: string): Promise<void> {
    const response = await this.auth.query<DeleteLoginScreenImageMutation>({
      query: DeleteLoginScreenImageDocument,
      variables: { id },
    });
    if (response.errors?.length || response.data?.deleteLoginScreenImage !== true) {
      throw new Error(this.errorMessage(response, 'delete the login-screen image'));
    }
  }

  /**
   * Uploads an image with the GraphQL multipart spec. Apollo's JSON link
   * cannot carry `File` values, so the upload goes through a raw `fetch`
   * with the `operations`/`map` parts the backend's multipart transport
   * expects.
   */
  async upload(file: File): Promise<LoginScreenImage> {
    if (file.size <= 0 || file.size > MAX_LOGIN_SCREEN_IMAGE_SIZE) {
      throw new Error('Image must be between 1 byte and 5 MiB.');
    }
    const formData = new FormData();
    formData.append(
      'operations',
      JSON.stringify({
        operationName: 'UploadLoginScreenImage',
        query: `mutation UploadLoginScreenImage($file: Upload!) {
  uploadLoginScreenImage(file: $file) { id imageUrl altText isActive createdAt }
}`,
        variables: { file: null },
      }),
    );
    formData.append('map', JSON.stringify({ '1': ['variables.file'] }));
    formData.append('1', file);
    const headers: Record<string, string> = {};
    const token = this.authState.accessToken();
    if (token) {
      headers['Authorization'] = `Bearer ${token}`;
    }
    const response = await fetch('/query', { method: 'POST', body: formData, headers });
    const payload = (await response.json().catch(() => null)) as
      | {
          data?: { uploadLoginScreenImage?: LoginScreenImage };
          errors?: { message?: string; extensions?: { code?: string } }[];
        }
      | null;
    const error = payload?.errors?.[0];
    if (error) {
      throw new Error(`${error.extensions?.code ?? 'INTERNAL'}: ${error.message ?? 'upload failed'}`);
    }
    const image = payload?.data?.uploadLoginScreenImage;
    if (!image) {
      throw new Error('Upload failed: no image was returned.');
    }
    return image;
  }

  private errorMessage(response: GraphQLResponse<unknown>, action: string): string {
    const error = response.errors?.[0];
    return `${graphQLErrorCode(error) ?? 'INTERNAL'}: ${error?.message ?? `Unable to ${action}.`}`;
  }
}
