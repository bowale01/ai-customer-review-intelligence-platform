@echo off
REM ============================================
REM Deploy the Review Intelligence Platform (Windows)
REM Run: infrastructure\deploy.bat
REM ============================================

set STACK_NAME=review-intelligence-dev
set TEMPLATE=infrastructure\template.yaml
set REGION=us-east-1
set ENVIRONMENT=dev

echo 🚀 Deploying AI Customer Review Intelligence Platform...
echo    Stack: %STACK_NAME%
echo    Region: %REGION%
echo    Environment: %ENVIRONMENT%
echo.

REM Validate template
echo ✅ Validating CloudFormation template...
aws cloudformation validate-template --template-body file://%TEMPLATE% --region %REGION%
if %ERRORLEVEL% neq 0 (
    echo ❌ Template validation failed!
    exit /b 1
)

REM Deploy stack
echo 📦 Deploying stack...
aws cloudformation deploy ^
  --template-file %TEMPLATE% ^
  --stack-name %STACK_NAME% ^
  --parameter-overrides Environment=%ENVIRONMENT% ProjectName=review-intelligence ^
  --capabilities CAPABILITY_NAMED_IAM ^
  --region %REGION% ^
  --no-fail-on-empty-changeset

if %ERRORLEVEL% neq 0 (
    echo ❌ Deployment failed!
    exit /b 1
)

REM Get outputs
echo.
echo 📋 Stack Outputs:
aws cloudformation describe-stacks --stack-name %STACK_NAME% --region %REGION% --query "Stacks[0].Outputs[*].[OutputKey,OutputValue]" --output table

echo.
echo ✅ Deployment complete!
echo.
echo Next steps:
echo   1. Copy the bucket/table names from above into backend\go-api\.env
echo   2. Run: cd backend\go-api ^&^& go run .
echo   3. Run: cd frontend ^&^& npm run dev
