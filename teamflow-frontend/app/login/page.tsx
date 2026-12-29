import LoginForm from "@/features/auth/components/login-form";

const Login = () => {
  return (
    <main className="flex min-h-screen items-center justify-center bg-slate-50 px-4 py-12">
      <div className="w-full max-w-md">
        {/* Brand */}
        <div className="mb-8 text-center">
          <h1 className="text-3xl font-bold tracking-tight text-slate-900">
            TeamFlow
          </h1>
          <p className="mt-2 text-sm text-slate-500">
            Manage your team&apos;s work, together.
          </p>
        </div>

        {/* Login Card */}
        <section className="rounded-xl border border-slate-200 bg-white p-6 shadow-sm sm:p-8">
          <div className="mb-6">
            <h2 className="text-2xl font-semibold tracking-tight text-slate-900">
              Welcome back
            </h2>
            <p className="mt-2 text-sm text-slate-500">
              Sign in to your TeamFlow account to continue.
            </p>
          </div>

          <LoginForm />
        </section>

        {/* Footer */}
        <p className="mt-6 text-center text-sm text-slate-500">
          © 2026 TeamFlow. All rights reserved.
        </p>
      </div>
    </main>
  );
};

export default Login;
