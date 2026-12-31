import { Component, inject, OnInit, signal } from '@angular/core';
import { ButtonModule } from '@openng/optimus-ui/button';
import { MessageModule } from '@openng/optimus-ui/message';
import { TagModule } from '@openng/optimus-ui/tag';
import {
  LoginScreenImage,
  LoginScreenService,
  MAX_LOGIN_SCREEN_IMAGE_SIZE,
} from '../../services/login-screen.service';

/**
 * Admin management of the full-screen photo behind the sign-in screen.
 * Uploads, set-active and delete require the `login_screen.manage`
 * permission; the backend remains the permission boundary.
 */
@Component({
  selector: 'app-login-screen',
  imports: [ButtonModule, MessageModule, TagModule],
  templateUrl: './login-screen.component.html',
})
export class LoginScreenComponent implements OnInit {
  private readonly loginScreen = inject(LoginScreenService);

  protected readonly images = signal<LoginScreenImage[]>([]);
  protected readonly loading = signal(false);
  protected readonly uploading = signal(false);
  protected readonly errorMessage = signal<string | null>(null);
  protected readonly notice = signal<string | null>(null);
  protected readonly selectedFile = signal<File | null>(null);

  ngOnInit(): void {
    void this.refresh();
  }

  protected async refresh(): Promise<void> {
    this.loading.set(true);
    this.errorMessage.set(null);
    try {
      this.images.set(await this.loginScreen.list());
    } catch (error) {
      this.errorMessage.set(
        error instanceof Error ? error.message : 'Unable to load the login-screen images.',
      );
    } finally {
      this.loading.set(false);
    }
  }

  protected onFileSelected(event: Event): void {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0] ?? null;
    this.selectedFile.set(file);
    this.errorMessage.set(null);
    if (file && file.size > MAX_LOGIN_SCREEN_IMAGE_SIZE) {
      this.errorMessage.set('Image must be 5 MiB or smaller.');
    }
  }

  protected async upload(): Promise<void> {
    const file = this.selectedFile();
    if (!file || this.uploading()) {
      return;
    }
    this.uploading.set(true);
    this.errorMessage.set(null);
    this.notice.set(null);
    try {
      await this.loginScreen.upload(file);
      this.notice.set('Image uploaded.');
      await this.refresh();
    } catch (error) {
      this.errorMessage.set(
        error instanceof Error ? error.message : 'Upload failed. Please try again.',
      );
    } finally {
      this.uploading.set(false);
    }
  }

  protected async setActive(id: string): Promise<void> {
    this.errorMessage.set(null);
    try {
      await this.loginScreen.setActive(id);
      this.notice.set('Active login-screen image updated.');
      await this.refresh();
    } catch (error) {
      this.errorMessage.set(
        error instanceof Error ? error.message : 'Unable to set the active image.',
      );
    }
  }

  protected async remove(id: string): Promise<void> {
    this.errorMessage.set(null);
    try {
      await this.loginScreen.delete(id);
      this.notice.set('Image deleted.');
      await this.refresh();
    } catch (error) {
      this.errorMessage.set(
        error instanceof Error ? error.message : 'Unable to delete the image.',
      );
    }
  }
}
