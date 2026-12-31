import { isPlatformBrowser } from '@angular/common';
import { Component, inject, OnInit, PLATFORM_ID, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router } from '@angular/router';
import { ButtonModule } from '@openng/optimus-ui/button';
import { InputTextModule } from '@openng/optimus-ui/inputtext';
import { MessageModule } from '@openng/optimus-ui/message';
import { PasswordModule } from '@openng/optimus-ui/password';
import { AuthError, AuthService } from '../../services/auth.service';
import { LoginScreenImage, LoginScreenService } from '../../services/login-screen.service';

type Mode = 'login' | 'register';

/**
 * Public sign-in / create-account screen. On success the session is stored in
 * memory and the user is routed into the workspace.
 */
@Component({
  selector: 'app-login',
  imports: [
    ReactiveFormsModule,
    ButtonModule,
    InputTextModule,
    MessageModule,
    PasswordModule,
  ],
  templateUrl: './login.component.html',
})
export class LoginComponent implements OnInit {
  private readonly fb = inject(FormBuilder);
  private readonly auth = inject(AuthService);
  private readonly router = inject(Router);
  private readonly loginScreen = inject(LoginScreenService);
  private readonly platformId = inject(PLATFORM_ID);

  /** The active login-screen backdrop, or `null` for the gradient fallback. */
  protected readonly backgroundImage = signal<LoginScreenImage | null>(null);

  ngOnInit(): void {
    if (!isPlatformBrowser(this.platformId)) {
      return;
    }
    void this.loginScreen.activeImage().then((image) => this.backgroundImage.set(image));
  }

  protected readonly mode = signal<Mode>('login');
  protected readonly loading = signal(false);
  protected readonly errorMessage = signal<string | null>(null);
  protected readonly successMessage = signal<string | null>(null);

  protected readonly form = this.fb.nonNullable.group({
    email: ['', [Validators.required, Validators.email]],
    password: ['', Validators.required],
    displayName: [''],
  });

  protected switchMode(mode: Mode): void {
    this.mode.set(mode);
    this.errorMessage.set(null);
    this.successMessage.set(null);
  }

  async submit(): Promise<void> {
    if (this.form.invalid || this.loading()) {
      this.form.markAllAsTouched();
      return;
    }
    this.loading.set(true);
    this.errorMessage.set(null);
    this.successMessage.set(null);
    const { email, password, displayName } = this.form.getRawValue();
    try {
      if (this.mode() === 'register') {
        await this.auth.register({
          email: email.trim(),
          password,
          displayName: displayName.trim() || email.trim(),
        });
        this.switchMode('login');
        this.successMessage.set('Account created. Sign in to continue.');
        return;
      }
      await this.auth.login(email.trim(), password);
      await this.router.navigate(['/']);
    } catch (error) {
      if (error instanceof AuthError) {
        this.errorMessage.set(
          error.code === 'UNAUTHENTICATED'
            ? 'Invalid email or password.'
            : error.code === 'CONFLICT'
              ? 'That email is already registered.'
              : 'Something went wrong. Please try again.',
        );
      } else {
        this.errorMessage.set('Something went wrong. Please try again.');
      }
    } finally {
      this.loading.set(false);
    }
  }
}
